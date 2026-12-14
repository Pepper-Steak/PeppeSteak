package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	applending "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	"golang.org/x/crypto/ssh"
)

const testOrigin = "https://ui.example.test"

// tokenSession は Cookie の値を利用者 ID とする、検証済みのセッションを返す。
func tokenSession(userID string) appidentity.AuthenticatedSession {
	return appidentity.AuthenticatedSession{
		Reference:   "session-" + userID,
		UserID:      userID,
		Issuer:      "",
		Subject:     "",
		DisplayName: "",
	}
}

type apiClient struct {
	t      *testing.T
	server *httptest.Server
	db     *sql.DB
}

type testAPIConfig struct {
	overrides []func(*apiDependencies)
	server    openapi.StrictServerInterface
	auth      appidentity.SessionAuthenticator
	custom    bool
}

type testAPIOption func(*testAPIConfig)

func withLending(service *applending.Service) testAPIOption {
	return func(config *testAPIConfig) {
		config.overrides = append(config.overrides, func(deps *apiDependencies) {
			deps.lendings = service
		})
	}
}

func withHosts(service *applending.HostService) testAPIOption {
	return func(config *testAPIConfig) {
		config.overrides = append(config.overrides, func(deps *apiDependencies) {
			deps.hosts = service
		})
	}
}

func withAPI(
	server openapi.StrictServerInterface,
	authenticator appidentity.SessionAuthenticator,
) testAPIOption {
	return func(config *testAPIConfig) {
		config.server = server
		config.auth = authenticator
		config.custom = true
	}
}

func newTestAPI(t *testing.T, options ...testAPIOption) *apiClient {
	t.Helper()

	testConfig := testAPIConfig{}
	for _, option := range options {
		option(&testConfig)
	}

	if testConfig.custom {
		handler, err := httpapi.NewHandler(httpapi.Config{
			Server:        testConfig.server,
			Authenticator: testConfig.auth,
			AllowedOrigin: testOrigin,
			Logger:        slog.New(slog.DiscardHandler),
		})
		if err != nil {
			t.Fatal(err)
		}

		return startTestAPI(t, handler, nil)
	}

	ctx := context.Background()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	cfg := config{listen: "127.0.0.1:0", databasePath: "", allowedOrigin: testOrigin, devAuth: true}

	logger := slog.New(slog.DiscardHandler)

	deps, err := newAPIDependencies(ctx, db, logger)
	if err != nil {
		t.Fatal(err)
	}

	for _, override := range testConfig.overrides {
		override(deps)
	}

	handler, _, err := newRootHandler(ctx, cfg, logger, deps, testConsoleFiles())
	if err != nil {
		t.Fatal(err)
	}

	return startTestAPI(t, handler, db)
}

func startTestAPI(t *testing.T, handler http.Handler, db *sql.DB) *apiClient {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return &apiClient{t: t, server: server, db: db}
}

type response struct {
	status int
	header http.Header
	body   []byte
}

func (r response) json(t *testing.T, target any) {
	t.Helper()

	err := json.Unmarshal(r.body, target)
	if err != nil {
		t.Fatalf("decode %q: %v", r.body, err)
	}
}

func (c *apiClient) login(user string) string {
	c.t.Helper()

	res := c.raw(http.MethodPost, "/dev/login/"+user, nil, map[string]string{
		"Origin":         testOrigin,
		"Sec-Fetch-Site": "same-origin",
	})
	if res.status != http.StatusNoContent {
		c.t.Fatalf("login %s: status %d", user, res.status)
	}

	if got := res.header.Get("Cache-Control"); got != "no-store" {
		c.t.Fatalf("login Cache-Control = %q, want no-store", got)
	}

	for _, cookie := range (&http.Response{Header: res.header}).Cookies() {
		if cookie.Name == "__Host-session" {
			return cookie.Value
		}
	}

	c.t.Fatal("login did not set __Host-session")

	return ""
}

func (c *apiClient) raw(method, path string, body []byte, headers map[string]string) response {
	c.t.Helper()

	req, err := http.NewRequestWithContext(
		context.Background(),
		method,
		c.server.URL+path,
		bytes.NewReader(body),
	)
	if err != nil {
		c.t.Fatal(err)
	}

	for name, value := range headers {
		req.Header.Set(name, value)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}

	defer func() { _ = res.Body.Close() }()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		c.t.Fatal(err)
	}

	return response{status: res.StatusCode, header: res.Header, body: data}
}

func (c *apiClient) rawRecorder(
	method, path string,
	body []byte,
	headers map[string]string,
) *httptest.ResponseRecorder {
	c.t.Helper()

	res := c.raw(method, path, body, headers)
	recorder := httptest.NewRecorder()

	for name, values := range res.header {
		for _, value := range values {
			recorder.Header().Add(name, value)
		}
	}

	recorder.WriteHeader(res.status)
	_, _ = recorder.Write(res.body)

	return recorder
}

func (c *apiClient) as(session, method, path string, body any) response {
	c.t.Helper()

	var payload []byte

	if body != nil {
		var err error

		payload, err = json.Marshal(body)
		if err != nil {
			c.t.Fatal(err)
		}
	}

	return c.raw(method, "/api/v1"+path, payload, map[string]string{
		"Cookie":         "__Host-session=" + session,
		"Origin":         testOrigin,
		"Sec-Fetch-Site": "same-origin",
		"Content-Type":   "application/json",
	})
}

type problem struct {
	Code   string         `json:"code"`
	Status int            `json:"status"`
	Detail string         `json:"detail"`
	Errors []fieldProblem `json:"errors"`
}

type fieldProblem struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

func requireProblem(t *testing.T, res response, status int, code string) problem {
	t.Helper()

	if res.status != status {
		t.Fatalf("status = %d, want %d; body %s", res.status, status, res.body)
	}

	if got := res.header.Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("content type = %q, want application/problem+json", got)
	}

	var prob problem

	res.json(t, &prob)

	if prob.Code != code || prob.Status != status {
		t.Fatalf("problem = %+v, want code %q status %d", prob, code, status)
	}

	return prob
}

func ed25519Line(t *testing.T) testKey {
	t.Helper()

	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	sshKey, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}

	return testKey{
		line:        strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sshKey))),
		fingerprint: ssh.FingerprintSHA256(sshKey),
	}
}

type testKey struct {
	line        string
	fingerprint string
}

type sshKeyBody struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Fingerprint string `json:"fingerprint"`
}

func pemBytes(block *pem.Block) []byte {
	return pem.EncodeToMemory(block)
}
