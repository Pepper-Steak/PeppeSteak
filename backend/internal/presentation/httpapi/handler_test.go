package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

type testAuthenticator struct{}

func (testAuthenticator) Authenticate(context.Context, string) (identity.Principal, error) {
	return identity.Principal{UserID: "user-1", Role: "owner"}, nil
}

type readTrackingBody struct{ reads int }

func (b *readTrackingBody) Read([]byte) (int, error) {
	b.reads++

	return 0, io.EOF
}

func (*readTrackingBody) Close() error { return nil }

func TestHandlerValidatesJSONBodies(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(Config{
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

			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/ssh-keys",
				strings.NewReader(test.body),
			)
			if test.contentType != "" {
				request.Header.Set("Content-Type", test.contentType)
			}
			request.Header.Set("Origin", "https://ui.example.test")
			request.Header.Set("Sec-Fetch-Site", "same-origin")
			request.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "session"})

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, test.wantStatus, response.Body)
			}
		})
	}
}

func TestHandlerAuthenticatesBeforeReadingBody(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(Config{
		Server:        openapi.Unimplemented{},
		Authenticator: testAuthenticator{},
		AllowedOrigin: "https://ui.example.test",
		Logger:        logger,
	})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/ssh-keys", nil)
	body := &readTrackingBody{}
	request.Body = body
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusUnauthorized, response.Body)
	}
	if body.reads != 0 {
		t.Fatalf("unauthenticated request body was read %d times", body.reads)
	}
}
