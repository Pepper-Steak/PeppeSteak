package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httprequest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

type panickingServer struct {
	openapi.Unimplemented

	value any
}

func (s panickingServer) ListSSHKeys(
	context.Context,
	openapi.ListSSHKeysRequestObject,
) (openapi.ListSSHKeysResponseObject, error) {
	panic(s.value)
}

func logRecords(t *testing.T, output string) []map[string]any {
	t.Helper()

	var records []map[string]any

	for line := range strings.SplitSeq(strings.TrimSpace(output), "\n") {
		var record map[string]any

		err := json.Unmarshal([]byte(line), &record)
		if err != nil {
			t.Fatalf("invalid JSON log %q: %v", line, err)
		}

		records = append(records, record)
	}

	return records
}

func findRecord(records []map[string]any, message string) map[string]any {
	for _, record := range records {
		if record["msg"] == message {
			return record
		}
	}

	return nil
}

func sshKeysRequest(t *testing.T) *http.Request {
	t.Helper()

	return httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"/api/v1/ssh-keys",
		http.NoBody,
	)
}

func TestHandlerLogsAccessOfRejectedLogin(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name          string
		authenticator identity.SessionAuthenticator
		cookie        bool
	}{
		{name: "no session cookie", authenticator: testAuthenticator{}, cookie: false},
		{name: "invalid session", authenticator: rejectingAuthenticator{}, cookie: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var output strings.Builder

			handler := mustNewHandler(t, Config{
				Server:        openapi.Unimplemented{},
				Authenticator: testCase.authenticator,
				AllowedOrigin: "https://ui.example.test",
				Logger:        slog.New(slog.NewJSONHandler(&output, nil)),
			})
			request := sshKeysRequest(t)

			if testCase.cookie {
				request.AddCookie(sessionCookie("session"))
			}

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d", response.Code)
			}

			access := findRecord(logRecords(t, output.String()), "http request")
			if access == nil || access["status"] != float64(http.StatusUnauthorized) ||
				access["method"] != http.MethodGet || access["path"] != "/api/v1/ssh-keys" ||
				access["user_id"] != "" ||
				access["request_id"] != response.Header().Get(httprequest.RequestIDHeader) {
				t.Fatalf("access log of the rejected request = %+v (%s)", access, output.String())
			}
		})
	}
}

func TestHandlerRecoversPanicAsLoggedInternalError(t *testing.T) {
	t.Parallel()

	var output strings.Builder

	handler := mustNewHandler(t, Config{
		Server:        panickingServer{value: "broken invariant"},
		Authenticator: testAuthenticator{},
		AllowedOrigin: "https://ui.example.test",
		Logger:        slog.New(slog.NewJSONHandler(&output, nil)),
	})
	request := sshKeysRequest(t)
	request.AddCookie(sessionCookie("session"))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError ||
		response.Header().Get("Content-Type") != problemContentType ||
		!strings.Contains(response.Body.String(), `"code":"internal"`) ||
		strings.Contains(response.Body.String(), "broken invariant") {
		t.Fatalf("response = %d %s", response.Code, response.Body)
	}

	records := logRecords(t, output.String())

	panicked := findRecord(records, "http handler panicked")

	stack, ok := panicked["stack"].(string)
	if !ok {
		t.Fatalf("panic record without stack: %+v", panicked)
	}

	if panicked == nil || panicked["panic"] != "broken invariant" ||
		panicked["user_id"] != "user-1" || panicked["level"] != "ERROR" ||
		!strings.Contains(stack, "ListSSHKeys") {
		t.Fatalf("panic record = %+v", panicked)
	}

	access := findRecord(records, "http request")
	if access == nil || access["status"] != float64(http.StatusInternalServerError) ||
		access["request_id"] != panicked["request_id"] {
		t.Fatalf("access record = %+v", access)
	}
}

func TestHandlerKeepsAbortHandlerPanic(t *testing.T) {
	t.Parallel()

	handler := mustNewHandler(t, Config{
		Server:        panickingServer{value: http.ErrAbortHandler},
		Authenticator: testAuthenticator{},
		AllowedOrigin: "https://ui.example.test",
		Logger:        slog.New(slog.DiscardHandler),
	})
	request := sshKeysRequest(t)
	request.AddCookie(sessionCookie("session"))

	defer func() {
		recovered, ok := recover().(error)
		if !ok || !errors.Is(recovered, http.ErrAbortHandler) {
			t.Fatalf("recovered = %v, want http.ErrAbortHandler", recovered)
		}
	}()

	handler.ServeHTTP(httptest.NewRecorder(), request)
}

// partialSSHKeys は 200 と本文の一部を書いてから panic する応答。
type partialSSHKeys struct{}

func (partialSSHKeys) VisitListSSHKeysResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_, err := w.Write([]byte(`{"items":[`))
	if err != nil {
		return fmt.Errorf("write partial body: %w", err)
	}

	panic("broken encoder")
}

type partialResponseServer struct {
	openapi.Unimplemented
}

func (partialResponseServer) ListSSHKeys(
	context.Context,
	openapi.ListSSHKeysRequestObject,
) (openapi.ListSSHKeysResponseObject, error) {
	return partialSSHKeys{}, nil
}

// 応答を書き始めた後の panic は、接続を切って途中の本文を完結した応答に見せず、
// アクセスログには中断した error として残す。
func TestHandlerAbortsResponseThatPanicsAfterStarting(t *testing.T) {
	t.Parallel()

	var output strings.Builder

	handler := mustNewHandler(t, Config{
		Server:        partialResponseServer{},
		Authenticator: testAuthenticator{},
		AllowedOrigin: "https://ui.example.test",
		Logger:        slog.New(slog.NewJSONHandler(&output, nil)),
	})
	request := sshKeysRequest(t)
	request.AddCookie(sessionCookie("session"))

	func() {
		defer func() {
			recovered, ok := recover().(error)
			if !ok || !errors.Is(recovered, http.ErrAbortHandler) {
				t.Fatalf("recovered = %v, want http.ErrAbortHandler", recovered)
			}
		}()

		handler.ServeHTTP(httptest.NewRecorder(), request)
	}()

	records := logRecords(t, output.String())

	panicked := findRecord(records, "http handler panicked")
	if panicked == nil || panicked["panic"] != "broken encoder" {
		t.Fatalf("panic record = %+v", panicked)
	}

	access := findRecord(records, "http request")

	aborted, ok := access["aborted"].(bool)
	if !ok || !aborted || access["result"] != "error" ||
		access["level"] != "ERROR" || access["request_id"] != panicked["request_id"] {
		t.Fatalf("access record = %+v", access)
	}
}
