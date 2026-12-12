package console_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/console"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httprequest"
)

const (
	indexHTML = "<!doctype html><div id=\"root\"></div>"
	assetJS   = "console.log(1);"
)

func builtFiles() fstest.MapFS {
	return fstest.MapFS{
		"index.html":           {Data: []byte(indexHTML)},
		"assets/app-abc123.js": {Data: []byte(assetJS)},
		"favicon.svg":          {Data: []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"/>")},
	}
}

type result struct {
	status int
	header http.Header
	body   string
}

func serve(t *testing.T, files fstest.MapFS, method, target string) result {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, target, http.NoBody)
	rec := httptest.NewRecorder()
	console.NewHandler(files, slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)

	res := rec.Result()

	defer func() { _ = res.Body.Close() }()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}

	return result{status: res.StatusCode, header: res.Header, body: string(data)}
}

func TestServesIndexAndFiles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		target       string
		status       int
		contentType  string
		bodyContains string
		cache        string
	}{
		{"root", "/console/", 200, "text/html", "id=\"root\"", "no-cache"},
		{"client route", "/console/vms", 200, "text/html", "id=\"root\"", "no-cache"},
		{
			"nested client route",
			"/console/vms/vm-1",
			200,
			"text/html",
			"id=\"root\"",
			"no-cache",
		},
		{"explicit index", "/console/index.html", 200, "text/html", "id=\"root\"", "no-cache"},
		{
			"asset",
			"/console/assets/app-abc123.js",
			200,
			"text/javascript",
			assetJS,
			"public, max-age=31536000, immutable",
		},
		{"root file", "/console/favicon.svg", 200, "image/svg+xml", "<svg", "no-cache"},
		{
			"missing asset",
			"/console/assets/missing.js",
			404,
			"text/plain",
			"not found",
			"no-cache",
		},
		{"asset directory", "/console/assets/", 404, "text/plain", "not found", "no-cache"},
		{
			"asset directory without slash",
			"/console/assets",
			404,
			"text/plain",
			"not found",
			"no-cache",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := serve(t, builtFiles(), http.MethodGet, testCase.target)

			if res.status != testCase.status {
				t.Fatalf("status = %d, want %d", res.status, testCase.status)
			}

			gotType := res.header.Get("Content-Type")
			if !strings.HasPrefix(gotType, testCase.contentType) {
				t.Errorf("Content-Type = %q, want prefix %q", gotType, testCase.contentType)
			}

			if !strings.Contains(
				strings.ToLower(res.body),
				strings.ToLower(testCase.bodyContains),
			) {
				t.Errorf("body = %q, want to contain %q", res.body, testCase.bodyContains)
			}

			if got := res.header.Get("Cache-Control"); got != testCase.cache {
				t.Errorf("Cache-Control = %q, want %q", got, testCase.cache)
			}
		})
	}
}

func TestSecurityHeaders(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct{ name, target string }{
		{"index page", "/console/"},
		{"missing asset", "/console/assets/missing.js"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			target := testCase.target
			res := serve(t, builtFiles(), http.MethodGet, target)

			if got := res.header.Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("%s X-Content-Type-Options = %q", target, got)
			}

			if got := res.header.Get("Referrer-Policy"); got != "same-origin" {
				t.Errorf("%s Referrer-Policy = %q", target, got)
			}

			for name, want := range map[string]string{
				"Cross-Origin-Opener-Policy":   "same-origin",
				"Cross-Origin-Resource-Policy": "same-origin",
				"X-Robots-Tag":                 "noindex, nofollow",
			} {
				if got := res.header.Get(name); got != want {
					t.Errorf("%s %s = %q, want %q", target, name, got, want)
				}
			}

			permissions := res.header.Get("Permissions-Policy")
			if !strings.Contains(permissions, "camera=()") ||
				!strings.Contains(permissions, "microphone=()") ||
				strings.Contains(permissions, "clipboard") {
				t.Errorf("%s Permissions-Policy = %q", target, permissions)
			}

			csp := res.header.Get("Content-Security-Policy")
			if !strings.Contains(csp, "default-src 'self'") ||
				!strings.Contains(csp, "frame-ancestors 'none'") ||
				!strings.Contains(
					csp,
					"img-src 'self' data: https://avatars.githubusercontent.com;",
				) {
				t.Errorf("%s Content-Security-Policy = %q", target, csp)
			}
		})
	}
}

func TestTraversalNeverLeavesTheBuild(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct{ name, target string }{
		{"literal parent", "/console/../etc/passwd"},
		{"encoded separator", "/console/..%2fetc/passwd"},
		{"encoded parent", "/console/%2e%2e/%2e%2e/etc/passwd"},
		{"asset parent", "/console/assets/../../secret"},
		{"duplicate separator", "/console//etc/passwd"},
		{"windows separator", `/console/..\secret`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			res := serve(t, builtFiles(), http.MethodGet, testCase.target)

			if res.status >= http.StatusInternalServerError {
				t.Errorf("%s: status = %d", testCase.target, res.status)
			}

			if strings.Contains(res.body, "root:") || strings.Contains(res.body, assetJS) {
				t.Errorf("%s: unexpected body %q", testCase.target, res.body)
			}
		})
	}
}

func TestRejectsOtherMethods(t *testing.T) {
	t.Parallel()

	res := serve(t, builtFiles(), http.MethodPost, "/console/")

	if res.status != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", res.status)
	}

	if got := res.header.Get("Allow"); got != "GET, HEAD" {
		t.Errorf("Allow = %q", got)
	}
}

func TestHeadHasNoBody(t *testing.T) {
	t.Parallel()

	res := serve(t, builtFiles(), http.MethodHead, "/console/")

	if res.status != http.StatusOK || res.body != "" {
		t.Errorf("status = %d, body = %q", res.status, res.body)
	}
}

func TestNotBuilt(t *testing.T) {
	t.Parallel()

	if console.Built(fstest.MapFS{}) {
		t.Error("Built(empty) = true")
	}

	if !console.Built(builtFiles()) {
		t.Error("Built(built) = false")
	}

	for _, testCase := range []struct{ name, target string }{
		{"index page", "/console/"},
		{"client route", "/console/vms"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			res := serve(t, fstest.MapFS{}, http.MethodGet, testCase.target)

			if res.status != http.StatusServiceUnavailable {
				t.Errorf("%s: status = %d, want 503", testCase.target, res.status)
			}

			if got := res.header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
				t.Errorf("%s: Content-Type = %q", testCase.target, got)
			}

			if !strings.Contains(res.body, console.NotBuiltMessage) ||
				!strings.Contains(res.body, "pnpm run build ") {
				t.Errorf("%s: body = %q", testCase.target, res.body)
			}
		})
	}
}

func TestEmbeddedFilesOpen(t *testing.T) {
	t.Parallel()

	_, err := console.Files()
	if err != nil {
		t.Fatal(err)
	}
}

func TestContentTypeIsFixedPerExtension(t *testing.T) {
	t.Parallel()

	files := builtFiles()
	files["assets/app-abc123.css"] = &fstest.MapFile{Data: []byte("body{}")}

	tests := []struct {
		name        string
		target      string
		contentType string
	}{
		{name: "index", target: "/console/", contentType: "text/html; charset=utf-8"},
		{
			name:        "javascript",
			target:      "/console/assets/app-abc123.js",
			contentType: "text/javascript; charset=utf-8",
		},
		{
			name:        "stylesheet",
			target:      "/console/assets/app-abc123.css",
			contentType: "text/css; charset=utf-8",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := serve(t, files, http.MethodGet, testCase.target)

			if got := res.header.Get("Content-Type"); got != testCase.contentType {
				t.Errorf(
					"%s Content-Type = %q, want %q",
					testCase.target,
					got,
					testCase.contentType,
				)
			}
		})
	}
}

func TestETagAndConditionalRequest(t *testing.T) {
	t.Parallel()

	first := serve(t, builtFiles(), http.MethodGet, "/console/assets/app-abc123.js")

	etag := first.header.Get("ETag")
	if etag == "" {
		t.Fatal("ETag is empty")
	}

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"/console/assets/app-abc123.js",
		http.NoBody,
	)
	req.Header.Set("If-None-Match", etag)

	rec := httptest.NewRecorder()
	console.NewHandler(builtFiles(), slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotModified {
		t.Errorf("status = %d, want 304", rec.Code)
	}
}

func TestIndexETagIsSharedByClientRoutes(t *testing.T) {
	t.Parallel()

	root := serve(t, builtFiles(), http.MethodGet, "/console/").header.Get("ETag")
	route := serve(t, builtFiles(), http.MethodGet, "/console/vms").header.Get("ETag")

	if root == "" || root != route {
		t.Errorf("ETag of / = %q, of /vms = %q", root, route)
	}
}

// unseekableFS serves files that do not implement io.Seeker.
type unseekableFS struct{ fstest.MapFS }

func (u unseekableFS) Open(name string) (fs.File, error) {
	file, err := u.MapFS.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}

	return struct{ fs.File }{file}, nil
}

func TestUnseekableFileIsAnInternalError(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"/console/",
		http.NoBody,
	)
	req.RemoteAddr = "192.0.2.10:4321"
	rec := httptest.NewRecorder()

	var logs bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	handler := httprequest.WithRequestID(logger)(
		httprequest.WithSourceIP(nil)(console.NewHandler(unseekableFS{builtFiles()}, logger)),
	)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}

	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("log records = %d, want 1: %q", len(lines), logs.String())
	}

	var record map[string]any

	err := json.Unmarshal([]byte(lines[0]), &record)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]any{
		"level":      "ERROR",
		"result":     "error",
		"file":       "index.html",
		"request_id": rec.Header().Get(httprequest.RequestIDHeader),
		"user_id":    "",
		"source_ip":  "192.0.2.10",
	}
	for key, value := range want {
		if record[key] != value {
			t.Errorf("log %s = %v, want %v: %+v", key, record[key], value, record)
		}
	}

	if record["request_id"] == "" {
		t.Errorf("request_id is empty: %+v", record)
	}
}
