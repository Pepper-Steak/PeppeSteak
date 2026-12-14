package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

const consoleIndex = "<!doctype html><div id=\"root\"></div>"

func testConsoleFiles() fstest.MapFS {
	return fstest.MapFS{"index.html": {Data: []byte(consoleIndex)}}
}

// unseekableConsoleFiles serves files that do not implement io.Seeker, so serving them fails.
type unseekableConsoleFiles struct{ fstest.MapFS }

func (u unseekableConsoleFiles) Open(name string) (fs.File, error) {
	file, err := u.MapFS.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}

	return struct{ fs.File }{file}, nil
}

// loggedResponse is a response and the log records with the message asked for.
type loggedResponse struct {
	rec     *httptest.ResponseRecorder
	records []map[string]any
}

// serveConsoleWithLogs sends one request through the composed root handler, as if it came
// through the trusted proxy 192.0.2.10 for the client 198.51.100.7, and returns the log
// records with the given message.
func serveConsoleWithLogs(t *testing.T, files fs.FS, target, message string) loggedResponse {
	t.Helper()

	ctx := context.Background()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "console.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	var logs bytes.Buffer

	cfg := config{
		listen:         "127.0.0.1:0",
		databasePath:   "",
		allowedOrigin:  testOrigin,
		trustedProxies: []netip.Prefix{netip.MustParsePrefix("192.0.2.10/32")},
		devAuth:        false,
	}

	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	deps, err := newAPIDependencies(ctx, db, logger)
	if err != nil {
		t.Fatal(err)
	}

	handler, _, err := newRootHandler(ctx, cfg, logger, deps, files)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, http.NoBody)
	req.RemoteAddr = "192.0.2.10:4321"
	req.Header.Set("X-Forwarded-For", "198.51.100.7")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var records []map[string]any

	for line := range strings.Lines(logs.String()) {
		var record map[string]any

		err := json.Unmarshal([]byte(line), &record)
		if err != nil {
			t.Fatalf("invalid JSON log %q: %v", line, err)
		}

		if record["msg"] == message {
			records = append(records, record)
		}
	}

	return loggedResponse{rec: rec, records: records}
}

// requireLogFields fails unless record has every key of want with the same value.
func requireLogFields(t *testing.T, record, want map[string]any) {
	t.Helper()

	for key, value := range want {
		if record[key] != value {
			t.Errorf("log %s = %v, want %v: %+v", key, record[key], value, record)
		}
	}
}

func TestConsoleRequestIsLoggedWithRequestIDAndSourceIP(t *testing.T) {
	t.Parallel()

	got := serveConsoleWithLogs(t, testConsoleFiles(), "/console/vms", "http request")
	rec, records := got.rec, got.records

	requestID := rec.Header().Get("X-Request-ID")
	if rec.Code != http.StatusOK || requestID == "" {
		t.Fatalf("status = %d, X-Request-ID = %q", rec.Code, requestID)
	}

	if len(records) != 1 {
		t.Fatalf("access log records = %d, want 1: %+v", len(records), records)
	}

	requireLogFields(t, records[0], map[string]any{
		"level":      "INFO",
		"result":     "success",
		"request_id": requestID,
		"user_id":    "",
		"source_ip":  "198.51.100.7",
		"method":     http.MethodGet,
		"path":       "/console/vms",
		"status":     float64(http.StatusOK),
	})
}

func TestConsoleFailureIsLoggedWithRequestIDAndSourceIP(t *testing.T) {
	t.Parallel()

	files := unseekableConsoleFiles{testConsoleFiles()}

	got := serveConsoleWithLogs(t, files, "/console/", "serve console file")
	rec, records := got.rec, got.records

	requestID := rec.Header().Get("X-Request-ID")
	if rec.Code != http.StatusInternalServerError || requestID == "" {
		t.Fatalf("status = %d, X-Request-ID = %q", rec.Code, requestID)
	}

	if len(records) != 1 {
		t.Fatalf("failure log records = %d, want 1: %+v", len(records), records)
	}

	requireLogFields(t, records[0], map[string]any{
		"level":      "ERROR",
		"result":     "error",
		"request_id": requestID,
		"user_id":    "",
		"source_ip":  "198.51.100.7",
		"file":       "index.html",
	})
}

func TestConsoleServesIndexForClientRoutes(t *testing.T) {
	t.Parallel()

	client := newTestAPI(t)

	res := client.raw(http.MethodGet, "/console/vms", nil, nil)
	if res.status != http.StatusOK || string(res.body) != consoleIndex {
		t.Fatalf("status = %d, body = %q", res.status, res.body)
	}

	if got := res.header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("Content-Type = %q", got)
	}
}

func TestConsoleRedirectsToTrailingSlash(t *testing.T) {
	t.Parallel()

	client := newTestAPI(t)
	noRedirect := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	req, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		client.server.URL+"/console",
		http.NoBody,
	)
	if err != nil {
		t.Fatal(err)
	}

	res, err := noRedirect.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusTemporaryRedirect {
		t.Fatalf("status = %d, want 307", res.StatusCode)
	}

	if got := res.Header.Get("Location"); got != "/console/" {
		t.Errorf("Location = %q", got)
	}
}

func TestUnknownAPIPathIsNotHiddenByConsole(t *testing.T) {
	t.Parallel()

	client := newTestAPI(t)
	session := client.login("dev-alice")

	res := client.as(session, http.MethodGet, "/does-not-exist", nil)
	requireProblem(t, res, http.StatusNotFound, "route.not_found")

	anonymous := client.raw(http.MethodGet, "/api/v1/does-not-exist", nil, nil)
	if anonymous.status != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, want 401", anonymous.status)
	}
}
