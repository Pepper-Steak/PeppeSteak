package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	applending "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	"golang.org/x/crypto/ssh"
)

const testOrigin = "https://ui.example.test"

// apiClient talks to the real handler stack (HTTP → use cases → SQLite) over httptest.
type apiClient struct {
	t      *testing.T
	server *httptest.Server
	db     *sql.DB
}

type testAPIConfig struct {
	lendings *applending.Service
	hosts    *applending.HostService
}

type testAPIOption func(*testAPIConfig)

func withLending(service *applending.Service) testAPIOption {
	return func(config *testAPIConfig) { config.lendings = service }
}

func withHosts(service *applending.HostService) testAPIOption {
	return func(config *testAPIConfig) { config.hosts = service }
}

func newTestAPI(t *testing.T, options ...testAPIOption) *apiClient {
	t.Helper()

	testConfig := testAPIConfig{}
	for _, option := range options {
		option(&testConfig)
	}

	ctx := context.Background()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	cfg := config{listen: "127.0.0.1:0", databasePath: "", allowedOrigin: testOrigin, devAuth: true}

	handler, _, err := newHandlerWithLending(
		ctx,
		cfg,
		db,
		slog.New(slog.DiscardHandler),
		testConfig.lendings,
		testConfig.hosts,
		testConsoleFiles(),
	)
	if err != nil {
		t.Fatal(err)
	}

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

// login returns the session cookie value for a seeded development user.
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

// as sends a request like the UI would: with the session cookie and same-origin headers.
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

func TestAuthentication(t *testing.T) {
	t.Parallel()

	api := newTestAPI(t)

	t.Run("no session", func(t *testing.T) {
		t.Parallel()

		res := api.raw(http.MethodGet, "/api/v1/ssh-keys", nil, nil)
		requireProblem(t, res, http.StatusUnauthorized, "auth.unauthenticated")
	})

	t.Run("unknown session", func(t *testing.T) {
		t.Parallel()

		requireProblem(
			t,
			api.as("forged", http.MethodGet, "/me", nil),
			http.StatusUnauthorized,
			"auth.unauthenticated",
		)
	})

	t.Run("unknown path also needs a session", func(t *testing.T) {
		t.Parallel()

		res := api.raw(http.MethodGet, "/api/v1/no-such-route", nil, nil)
		requireProblem(t, res, http.StatusUnauthorized, "auth.unauthenticated")
	})

	t.Run("state-changing unknown path also needs a session", func(t *testing.T) {
		t.Parallel()

		res := api.raw(http.MethodPost, "/api/v1/no-such-route", nil, nil)
		requireProblem(t, res, http.StatusUnauthorized, "auth.unauthenticated")
	})

	t.Run("dev login of an unknown user", func(t *testing.T) {
		t.Parallel()

		res := api.raw(
			http.MethodPost,
			"/dev/login/nobody",
			nil,
			map[string]string{
				"Origin":         testOrigin,
				"Sec-Fetch-Site": "same-origin",
			},
		)
		if res.status != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", res.status)
		}
	})

	t.Run("dev login rejects a cross-origin request", func(t *testing.T) {
		t.Parallel()

		res := api.raw(
			http.MethodPost,
			"/dev/login/dev-owner",
			nil,
			map[string]string{
				"Origin":         "https://foreign.example",
				"Sec-Fetch-Site": "cross-site",
			},
		)
		if res.status != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", res.status)
		}

		if got := res.header.Get("Set-Cookie"); got != "" {
			t.Fatalf("cross-origin login set a cookie: %q", got)
		}
	})

	t.Run("me", func(t *testing.T) {
		t.Parallel()

		res := api.as(api.login("dev-alice"), http.MethodGet, "/me", nil)
		if res.status != http.StatusOK {
			t.Fatalf("status = %d; body %s", res.status, res.body)
		}

		if got := res.header.Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", got)
		}

		type borrower struct {
			Kind              string `json:"kind"`
			ID                string `json:"id"`
			DisplayName       string `json:"displayName"`
			OrganizationAdmin bool   `json:"organizationAdmin"`
		}

		var profile struct {
			ID                    string     `json:"id"`
			Role                  string     `json:"role"`
			CanCreateOrganization bool       `json:"canCreateOrganization"`
			Borrowers             []borrower `json:"borrowers"`
		}

		res.json(t, &profile)

		if profile.ID != "dev-alice" || profile.Role != "borrower" {
			t.Errorf("me = %+v", profile)
		}

		self := borrower{
			Kind: "user", ID: "dev-alice", DisplayName: "dev-alice", OrganizationAdmin: false,
		}
		if len(profile.Borrowers) != 1 || profile.Borrowers[0] != self {
			t.Errorf("borrowers = %+v, want only %+v", profile.Borrowers, self)
		}

		// 組織の経路を持たない個人の借り手は組織を申請でき、false の項目も省略せずに返す。
		for _, field := range []string{`"canCreateOrganization":true`, `"organizationAdmin":false`} {
			if !strings.Contains(string(res.body), field) {
				t.Errorf("body %s does not contain %s", res.body, field)
			}
		}
	})
}

func TestStateChangingRequestsMustBeSameOrigin(t *testing.T) {
	t.Parallel()

	api := newTestAPI(t)
	session := api.login("dev-alice")
	edKey := ed25519Line(t)

	body, err := json.Marshal(map[string]string{"name": "laptop", "publicKey": edKey.line})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		headers map[string]string
	}{
		{name: "no Origin", headers: map[string]string{"Sec-Fetch-Site": "same-origin"}},
		{
			name: "other Origin",
			headers: map[string]string{
				"Origin":         "https://evil.example.test",
				"Sec-Fetch-Site": "same-origin",
			},
		},
		{
			name:    "sibling subdomain (same-site)",
			headers: map[string]string{"Origin": testOrigin, "Sec-Fetch-Site": "same-site"},
		},
		{name: "no Sec-Fetch-Site", headers: map[string]string{"Origin": testOrigin}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			headers := map[string]string{
				"Cookie":       "__Host-session=" + session,
				"Content-Type": "application/json",
			}
			maps.Copy(headers, test.headers)

			res := api.raw(http.MethodPost, "/api/v1/ssh-keys", body, headers)
			requireProblem(t, res, http.StatusForbidden, "request.cross_origin")
		})
	}

	t.Run("nothing was stored", func(t *testing.T) {
		t.Parallel()

		var list struct {
			Items []sshKeyBody `json:"items"`
		}

		api.as(session, http.MethodGet, "/ssh-keys", nil).json(t, &list)

		if len(list.Items) != 0 {
			t.Errorf("items = %+v", list.Items)
		}
	})
}

//nolint:paralleltest,tparallel // the steps share state and must run in order
func TestSSHKeyLifecycle(t *testing.T) {
	t.Parallel()

	api := newTestAPI(t)
	alice := api.login("dev-alice")
	bob := api.login("dev-bob")
	generated := ed25519Line(t)
	line, fingerprint := generated.line, generated.fingerprint

	res := api.as(
		alice,
		http.MethodPost,
		"/ssh-keys",
		map[string]string{"name": "laptop", "publicKey": line + " alice@laptop"},
	)
	if res.status != http.StatusCreated {
		t.Fatalf("register: status %d; body %s", res.status, res.body)
	}

	var created sshKeyBody

	res.json(t, &created)

	if created.Name != "laptop" || created.Fingerprint != fingerprint || created.ID == "" {
		t.Fatalf("created = %+v, want fingerprint %s", created, fingerprint)
	}

	t.Run("owner sees it", func(t *testing.T) {
		var list struct {
			Items []sshKeyBody `json:"items"`
		}

		api.as(alice, http.MethodGet, "/ssh-keys", nil).json(t, &list)

		if len(list.Items) != 1 || list.Items[0] != created {
			t.Fatalf("items = %+v", list.Items)
		}
	})

	t.Run("another user does not see it", func(t *testing.T) {
		var list struct {
			Items []sshKeyBody `json:"items"`
		}

		api.as(bob, http.MethodGet, "/ssh-keys", nil).json(t, &list)

		if len(list.Items) != 0 {
			t.Fatalf("bob sees %+v", list.Items)
		}
	})

	t.Run("another user cannot delete it and learns nothing", func(t *testing.T) {
		missing := api.as(bob, http.MethodDelete, "/ssh-keys/"+created.ID, nil)
		requireProblem(t, missing, http.StatusNotFound, "ssh_key.not_found")

		unknown := api.as(bob, http.MethodDelete, "/ssh-keys/does-not-exist", nil)
		requireProblem(t, unknown, http.StatusNotFound, "ssh_key.not_found")

		if !bytes.Equal(missing.body, unknown.body) {
			t.Errorf(
				"another user's ID and an unknown ID must look identical:\n%s\n%s",
				missing.body,
				unknown.body,
			)
		}
	})

	t.Run("the same key cannot be registered again by anyone", func(t *testing.T) {
		body := map[string]string{"name": "again", "publicKey": line}

		requireProblem(
			t,
			api.as(alice, http.MethodPost, "/ssh-keys", body),
			http.StatusConflict,
			"ssh_key.already_registered",
		)
		requireProblem(
			t,
			api.as(bob, http.MethodPost, "/ssh-keys", body),
			http.StatusConflict,
			"ssh_key.already_registered",
		)
	})

	t.Run("owner deletes it", func(t *testing.T) {
		res := api.as(
			alice,
			http.MethodDelete,
			"/ssh-keys/"+created.ID,
			nil,
		)
		if res.status != http.StatusNoContent {
			t.Fatalf("status = %d; body %s", res.status, res.body)
		}

		requireProblem(
			t,
			api.as(alice, http.MethodDelete, "/ssh-keys/"+created.ID, nil),
			http.StatusNotFound,
			"ssh_key.not_found",
		)

		// Once deleted, the key can be registered by someone else.
		res = api.as(
			bob,
			http.MethodPost,
			"/ssh-keys",
			map[string]string{"name": "bobs", "publicKey": line},
		)
		if res.status != http.StatusCreated {
			t.Fatalf("status = %d; body %s", res.status, res.body)
		}
	})

	t.Run("successful key changes are audited", func(t *testing.T) {
		for _, action := range []string{"ssh_key.register", "ssh_key.delete"} {
			var reason string

			err := api.db.QueryRowContext(t.Context(), `
				SELECT reason FROM identity_audit_records
				WHERE action = ? AND actor_id = ? AND target = ? AND result = ?
			`, action, "dev-alice", "ssh_key/"+fingerprint, "success").Scan(&reason)
			if err != nil {
				t.Errorf("read audit record for %s: %v", action, err)

				continue
			}

			if reason != "normal" {
				t.Errorf("audit reason for %s = %q, want normal", action, reason)
			}
		}
	})
}

func TestRegisterSSHKeyRejectsBadKeys(t *testing.T) {
	t.Parallel()

	api := newTestAPI(t)
	session := api.login("dev-alice")

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	rsaPublic, err := ssh.NewPublicKey(&rsaKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	_, edPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	privateBlock, err := ssh.MarshalPrivateKey(edPrivate, "")
	if err != nil {
		t.Fatal(err)
	}

	edLine := ed25519Line(t).line

	tests := []struct {
		name      string
		keyName   string
		publicKey string
		code      string
		field     string
	}{
		{
			name:      "rsa",
			keyName:   "k",
			publicKey: string(ssh.MarshalAuthorizedKey(rsaPublic)),
			code:      "ssh_key.unsupported_type",
			field:     "publicKey",
		},
		{
			name:      "private key",
			keyName:   "k",
			publicKey: string(bytes.TrimSpace(pemBytes(privateBlock))),
			code:      "ssh_key.private_key",
			field:     "publicKey",
		},
		{
			name:      "garbage",
			keyName:   "k",
			publicKey: "not a key",
			code:      "ssh_key.malformed",
			field:     "publicKey",
		},
		{
			name:      "type spoofed",
			keyName:   "k",
			publicKey: "ssh-ed25519 " + strings.Fields(string(ssh.MarshalAuthorizedKey(rsaPublic)))[1],
			code:      "ssh_key.malformed",
			field:     "publicKey",
		},
		{
			name:      "authorized_keys option",
			keyName:   "k",
			publicKey: `command="id" ` + edLine,
			code:      "ssh_key.malformed",
			field:     "publicKey",
		},
		{
			name:      "empty name",
			keyName:   "",
			publicKey: edLine,
			code:      "ssh_key.invalid_name",
			field:     "name",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			res := api.as(
				session,
				http.MethodPost,
				"/ssh-keys",
				map[string]string{"name": test.keyName, "publicKey": test.publicKey},
			)
			prob := requireProblem(t, res, http.StatusUnprocessableEntity, test.code)

			if len(prob.Errors) != 1 || prob.Errors[0].Field != test.field {
				t.Errorf("errors = %+v, want one error on %q", prob.Errors, test.field)
			}
		})
	}

	t.Run("malformed JSON", func(t *testing.T) {
		t.Parallel()

		res := api.raw(
			http.MethodPost,
			"/api/v1/ssh-keys",
			[]byte(`{"name":1,"publicKey":"x"}`),
			map[string]string{
				"Cookie":         "__Host-session=" + session,
				"Origin":         testOrigin,
				"Sec-Fetch-Site": "same-origin",
				"Content-Type":   "application/json",
			},
		)

		problem := requireProblem(t, res, http.StatusBadRequest, "request.malformed")
		if strings.Contains(problem.Detail, "json:") ||
			strings.Contains(problem.Detail, "RegisterSSHKeyJSONRequestBody") {
			t.Fatalf("problem detail exposes decoder internals: %q", problem.Detail)
		}
	})

	t.Run("invalid JSON syntax", func(t *testing.T) {
		t.Parallel()

		res := api.raw(http.MethodPost, "/api/v1/ssh-keys", []byte("{"), map[string]string{
			"Cookie":         "__Host-session=" + session,
			"Origin":         testOrigin,
			"Sec-Fetch-Site": "same-origin",
			"Content-Type":   "application/json",
		})
		requireProblem(t, res, http.StatusBadRequest, "request.malformed")
	})
}

func TestInstanceQueriesReadTheMigratedInventory(t *testing.T) {
	t.Parallel()

	api := newTestAPI(t)
	session := api.login("dev-alice")

	res := api.as(session, http.MethodGet, "/borrowers/dev-alice/instances", nil)
	if res.status != http.StatusOK {
		t.Fatalf("list status = %d, want 200; body %s", res.status, res.body)
	}

	var list struct {
		Items []json.RawMessage `json:"items"`
	}

	res.json(t, &list)

	if list.Items == nil || len(list.Items) != 0 {
		t.Fatalf("items = %v, want empty array; body %s", list.Items, res.body)
	}

	res = api.as(session, http.MethodGet, "/instances/missing", nil)
	requireProblem(t, res, http.StatusNotFound, "instance.not_found")
}

func TestIsLoopback(t *testing.T) {
	t.Parallel()

	for listen, want := range map[string]bool{
		"127.0.0.1:8080":          true,
		"[::1]:8080":              true,
		"localhost:8080":          false,
		"[::ffff:127.0.0.1]:8080": true,
		"0.0.0.0:8080":            false,
		":8080":                   false,
		"10.0.0.5:8080":           false,
		"garbage":                 false,
	} {
		if got := isLoopback(listen); got != want {
			t.Errorf("isLoopback(%q) = %v, want %v", listen, got, want)
		}
	}
}

func TestDevLoginRequiresDirectLoopbackRequest(t *testing.T) {
	t.Parallel()

	handler := requireDirectLoopback(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	tests := []struct {
		name       string
		remoteAddr string
		header     string
		wantStatus int
	}{
		{
			name:       "direct local request",
			remoteAddr: "127.0.0.1:8080",
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "request from another machine",
			remoteAddr: "192.0.2.8:8080",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "request forwarded by local proxy",
			remoteAddr: "127.0.0.1:8080",
			header:     "X-Forwarded-For",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodPost,
				"http://127.0.0.1:8080/dev/login/dev-owner",
				http.NoBody,
			)

			request.RemoteAddr = test.remoteAddr
			if test.header != "" {
				request.Header.Set(test.header, "203.0.113.5")
			}

			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}

func pemBytes(block *pem.Block) []byte {
	return pem.EncodeToMemory(block)
}
