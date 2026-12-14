package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httprequest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

var errAuditDatabaseUnavailable = errors.New("audit database unavailable")

func sessionCookie(value string) *http.Cookie {
	return &http.Cookie{
		Name:     SessionCookieName,
		Value:    value,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
}

type testAuthenticator struct{}

func (testAuthenticator) Authenticate(
	context.Context,
	string,
) (identity.AuthenticatedSession, error) {
	return identity.AuthenticatedSession{
		Reference:   "session-1",
		UserID:      "user-1",
		Issuer:      "",
		Subject:     "",
		DisplayName: "",
	}, nil
}

type recordingAuditRecorder struct {
	events []appaudit.Event
	err    error
}

func (r *recordingAuditRecorder) Record(_ context.Context, event *appaudit.Event) error {
	r.events = append(r.events, *event)

	return r.err
}

type rejectingAuthenticator struct{}

func (rejectingAuthenticator) Authenticate(
	context.Context,
	string,
) (identity.AuthenticatedSession, error) {
	return identity.AuthenticatedSession{}, apperror.Unauthenticated()
}

type readTrackingBody struct{ reads int }

func (b *readTrackingBody) Read([]byte) (int, error) {
	b.reads++

	return 0, io.EOF
}

func (*readTrackingBody) Close() error { return nil }

func TestHandlerValidatesJSONBodies(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.DiscardHandler)
	handler := mustNewHandler(t, Config{
		Server:        openapi.Unimplemented{},
		Authenticator: testAuthenticator{},
		AllowedOrigin: "https://ui.example.test",
		Logger:        logger,
	})

	tests := []struct {
		name        string
		body        string
		contentType string
		wantStatus  int
	}{
		{
			name:        "rejects trailing non-JSON data",
			body:        `{"name":"ok","publicKey":"ssh-ed25519 AAAA"} garbage`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "rejects a second JSON value",
			body:        `{"name":"ok","publicKey":"ssh-ed25519 AAAA"} {}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "ignores braces inside JSON strings",
			body:        `{"name":"} [ text","publicKey":"ssh-ed25519 AAAA"}`,
			contentType: "application/json",
			wantStatus:  http.StatusNotImplemented,
		},
		{
			name:       "rejects trailing non-JSON data without Content-Type",
			body:       `{"name":"ok","publicKey":"ssh-ed25519 AAAA"} garbage`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "rejects a body larger than the limit including trailing whitespace",
			body: `{"name":"ok","publicKey":"ssh-ed25519 AAAA"}` + strings.Repeat(
				" ",
				2*maxBodyBytes,
			),
			contentType: "application/json",
			wantStatus:  http.StatusRequestEntityTooLarge,
		},
		{
			name:        "preserves a valid JSON body for the generated handler",
			body:        `{"name":"ok","publicKey":"ssh-ed25519 AAAA"}`,
			contentType: "application/json",
			wantStatus:  http.StatusNotImplemented,
		},
		{
			name:       "accepts valid JSON without Content-Type",
			body:       `{"name":"ok","publicKey":"ssh-ed25519 AAAA"}`,
			wantStatus: http.StatusNotImplemented,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequestWithContext(t.Context(),
				http.MethodPost,
				"/api/v1/ssh-keys",
				strings.NewReader(test.body),
			)
			if test.contentType != "" {
				request.Header.Set("Content-Type", test.contentType)
			}

			request.Header.Set("Origin", "https://ui.example.test")
			request.Header.Set("Sec-Fetch-Site", "same-origin")
			request.AddCookie(sessionCookie("session"))

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf(
					"status = %d, want %d; body = %s",
					response.Code,
					test.wantStatus,
					response.Body,
				)
			}
		})
	}
}

func TestHandlerUsesProblemResponsesForUnknownRoutesAndMethods(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.DiscardHandler)
	handler := mustNewHandler(t, Config{
		Server:        openapi.Unimplemented{},
		Authenticator: testAuthenticator{},
		AllowedOrigin: "https://ui.example.test",
		Logger:        logger,
	})
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantCode   string
	}{
		{
			name:       "unknown path",
			method:     http.MethodGet,
			path:       "/api/v1/missing",
			wantStatus: http.StatusNotFound,
			wantCode:   "route.not_found",
		},
		{
			name:       "unsupported method",
			method:     http.MethodPut,
			path:       "/api/v1/ssh-keys",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "route.method_not_allowed",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequestWithContext(
				t.Context(),
				test.method,
				test.path,
				http.NoBody,
			)
			request.AddCookie(sessionCookie("session"))

			if test.method != http.MethodGet {
				request.Header.Set("Origin", "https://ui.example.test")
				request.Header.Set("Sec-Fetch-Site", "same-origin")
			}

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf(
					"status = %d, want %d; body = %s",
					response.Code,
					test.wantStatus,
					response.Body,
				)
			}

			contentType := response.Header().Get("Content-Type")
			if contentType != problemContentType {
				t.Fatalf("content type = %q, want %q", contentType, problemContentType)
			}

			var problem struct {
				Status int    `json:"status"`
				Code   string `json:"code"`
			}

			err := json.Unmarshal(response.Body.Bytes(), &problem)
			if err != nil {
				t.Fatalf("decode problem response: %v; body = %s", err, response.Body)
			}

			if problem.Status != test.wantStatus || problem.Code != test.wantCode {
				t.Fatalf(
					"problem = %+v, want status %d and code %q",
					problem,
					test.wantStatus,
					test.wantCode,
				)
			}

			if test.wantStatus == http.StatusMethodNotAllowed &&
				response.Header().Get("Allow") == "" {
				t.Fatal("405 response lost the Allow header")
			}
		})
	}
}

func TestHandlerAuthenticatesBeforeReadingBody(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.DiscardHandler)
	handler := mustNewHandler(t, Config{
		Server:        openapi.Unimplemented{},
		Authenticator: testAuthenticator{},
		AllowedOrigin: "https://ui.example.test",
		Logger:        logger,
	})
	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/api/v1/ssh-keys",
		http.NoBody,
	)
	body := &readTrackingBody{}
	request.Body = body
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf(
			"status = %d, want %d; body = %s",
			response.Code,
			http.StatusUnauthorized,
			response.Body,
		)
	}

	if body.reads != 0 {
		t.Fatalf("unauthenticated request body was read %d times", body.reads)
	}
}

func TestHandlerDoesNotAuditMissingSession(t *testing.T) {
	t.Parallel()

	recorder := &recordingAuditRecorder{}
	logger := slog.New(slog.DiscardHandler)
	handler := mustNewHandler(t, Config{
		Server:        openapi.Unimplemented{},
		Authenticator: testAuthenticator{},
		AuditLogger:   appaudit.NewService(recorder, logger),
		AllowedOrigin: "https://ui.example.test",
		Logger:        logger,
	})
	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/api/v1/ssh-keys?secret=ignored",
		http.NoBody,
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	if len(recorder.events) != 0 {
		t.Fatalf("audit events = %d, want none for a missing session", len(recorder.events))
	}
}

func TestHandlerSetsSecurityHeaders(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.DiscardHandler)
	handler := mustNewHandler(t, Config{
		Server:        openapi.Unimplemented{},
		Authenticator: testAuthenticator{},
		AllowedOrigin: "https://ui.example.test",
		Logger:        logger,
	})
	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"/api/v1/ssh-keys",
		http.NoBody,
	)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Header().Get("Cache-Control") != "no-store" ||
		response.Header().Get("X-Content-Type-Options") != "nosniff" ||
		response.Header().
			Get("Content-Security-Policy") !=
			"default-src 'none'; frame-ancestors 'none'" {
		t.Fatalf("security headers = %v", response.Header())
	}
}

func TestHandlerUsesForwardedIPOnlyFromTrustedProxy(t *testing.T) {
	t.Parallel()

	trustedProxies := []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}
	tests := []struct {
		name         string
		remoteAddr   string
		forwardedFor string
		wantIP       string
	}{
		{
			name:         "trusted proxy uses the rightmost forwarded address",
			remoteAddr:   "127.0.0.1:8080",
			forwardedFor: "203.0.113.9, 198.51.100.7",
			wantIP:       "198.51.100.7",
		},
		{
			name:         "untrusted peer cannot override its address",
			remoteAddr:   "192.0.2.8:8080",
			forwardedFor: "198.51.100.7",
			wantIP:       "192.0.2.8",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			recorder := &recordingAuditRecorder{}
			logger := slog.New(slog.DiscardHandler)
			handler := mustNewHandler(t, Config{
				Server:         openapi.Unimplemented{},
				Authenticator:  testAuthenticator{},
				AuditLogger:    appaudit.NewService(recorder, logger),
				AllowedOrigin:  "https://ui.example.test",
				TrustedProxies: trustedProxies,
				Logger:         logger,
			})
			request := httptest.NewRequestWithContext(
				t.Context(),
				http.MethodPost,
				"/api/v1/ssh-keys",
				http.NoBody,
			)
			request.RemoteAddr = test.remoteAddr
			request.Header.Set("X-Forwarded-For", test.forwardedFor)
			request.Header.Set("Origin", "https://foreign.example")
			request.Header.Set("Sec-Fetch-Site", "same-origin")
			request.AddCookie(sessionCookie("session"))

			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
			}

			if len(recorder.events) != 1 || recorder.events[0].SourceIP != test.wantIP {
				t.Fatalf("audit event = %+v, want source IP %q", recorder.events, test.wantIP)
			}
		})
	}
}

func TestHandlerAuditsCSRFRefusalAndIgnoresAuditFailure(t *testing.T) {
	t.Parallel()

	recorder := &recordingAuditRecorder{err: errAuditDatabaseUnavailable}
	logger := slog.New(slog.DiscardHandler)
	handler := mustNewHandler(t, Config{
		Server:        openapi.Unimplemented{},
		Authenticator: testAuthenticator{},
		AuditLogger:   appaudit.NewService(recorder, logger),
		AllowedOrigin: "https://ui.example.test",
		Logger:        logger,
	})
	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/api/v1/ssh-keys",
		http.NoBody,
	)
	request.Header.Set("Origin", "https://foreign.example")
	request.Header.Set("Sec-Fetch-Site", "cross-site")
	request.AddCookie(sessionCookie("must-not-be-recorded"))

	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
	}

	if len(recorder.events) != 1 {
		t.Fatalf("audit events = %d, want 1", len(recorder.events))
	}

	event := recorder.events[0]
	if event.Action != "csrf.denied" || event.Result != outcome.Denied() ||
		event.Reason != "csrf.origin_mismatch" {
		t.Fatalf("audit event = %+v", event)
	}

	if event.ActorID != "user-1" || event.RequestID == "" {
		t.Fatalf("audit event lacks actor or request ID: %+v", event)
	}
}

func TestHandlerLogsInvalidSessionWithoutAuditingOrRecordingCookie(t *testing.T) {
	t.Parallel()

	recorder := &recordingAuditRecorder{}

	var output strings.Builder

	logger := slog.New(slog.NewJSONHandler(&output, nil))
	handler := mustNewHandler(t, Config{
		Server:        openapi.Unimplemented{},
		Authenticator: rejectingAuthenticator{},
		AuditLogger:   appaudit.NewService(recorder, logger),
		AllowedOrigin: "https://ui.example.test",
		Logger:        logger,
	})
	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"/api/v1/ssh-keys",
		http.NoBody,
	)
	request.AddCookie(sessionCookie("secret-session-validator"))

	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	if len(recorder.events) != 0 {
		t.Fatalf("audit events = %+v", recorder.events)
	}

	if !strings.Contains(output.String(), "auth.invalid_session") {
		t.Fatalf("application log lacks invalid-session reason: %s", output.String())
	}

	for line := range strings.SplitSeq(strings.TrimSpace(output.String()), "\n") {
		var record map[string]any

		err := json.Unmarshal([]byte(line), &record)
		if err != nil {
			t.Fatalf("invalid JSON log %q: %v", line, err)
		}

		if record["result"] != "denied" || record["level"] != "WARN" {
			t.Fatalf("log line = %v, want result denied at WARN", record)
		}
	}

	if strings.Contains(output.String(), "secret-session-validator") ||
		strings.Contains(response.Body.String(), "secret-session-validator") {
		t.Fatal("session validator was recorded")
	}
}

func TestHandlerLogsRequestAndErrorWithCorrelationFields(t *testing.T) {
	t.Parallel()

	var output strings.Builder

	logger := slog.New(slog.NewJSONHandler(&output, nil))
	handler := mustNewHandler(t, Config{
		Server:        openapi.Unimplemented{},
		Authenticator: testAuthenticator{},
		AllowedOrigin: "https://ui.example.test",
		Logger:        logger,
	})
	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"/api/v1/ssh-keys",
		http.NoBody,
	)
	request.AddCookie(sessionCookie("session"))

	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotImplemented)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("log lines = %d, want error and request records: %s", len(lines), output.String())
	}

	for _, line := range lines {
		var record map[string]any

		err := json.Unmarshal([]byte(line), &record)
		if err != nil {
			t.Fatalf("invalid JSON log %q: %v", line, err)
		}

		if record["request_id"] != response.Header().Get(httprequest.RequestIDHeader) ||
			record["user_id"] != "user-1" || record["source_ip"] != "192.0.2.1" ||
			record["result"] != "error" || record["level"] != "ERROR" {
			t.Fatalf("request correlation fields missing: %+v", record)
		}
	}
}

func mustNewHandler(t *testing.T, cfg Config) http.Handler {
	t.Helper()

	handler, err := NewHandler(cfg)
	if err != nil {
		t.Fatal(err)
	}

	return handler
}
