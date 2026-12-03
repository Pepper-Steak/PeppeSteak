package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

func TestResultFromStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status int
		want   outcome.Result
	}{
		{http.StatusOK, outcome.Success()},
		{http.StatusAccepted, outcome.Success()},
		{http.StatusNoContent, outcome.Success()},
		{http.StatusFound, outcome.Success()},
		{http.StatusBadRequest, outcome.Rejected()},
		{http.StatusUnauthorized, outcome.Denied()},
		{http.StatusForbidden, outcome.Denied()},
		{http.StatusNotFound, outcome.Rejected()},
		{http.StatusMethodNotAllowed, outcome.Rejected()},
		{http.StatusConflict, outcome.Rejected()},
		{http.StatusGone, outcome.Rejected()},
		{http.StatusUnprocessableEntity, outcome.Rejected()},
		{http.StatusInternalServerError, outcome.Error()},
		{http.StatusNotImplemented, outcome.Error()},
		{http.StatusServiceUnavailable, outcome.Error()},
	}

	for _, test := range tests {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			t.Parallel()

			if got := resultFromStatus(test.status); got != test.want {
				t.Fatalf("resultFromStatus(%d) = %v, want %v", test.status, got, test.want)
			}
		})
	}
}

// すべての Kind で、Kind から status を経由した result と Kind から直接決めた result が一致する。
func TestResultFromStatusMatchesResultFromKind(t *testing.T) {
	t.Parallel()

	kinds := []apperror.Kind{
		apperror.KindInvalid,
		apperror.KindUnauthenticated,
		apperror.KindForbidden,
		apperror.KindNotFound,
		apperror.KindConflict,
		apperror.KindUnavailable,
		apperror.KindGone,
	}

	for _, kind := range kinds {
		status, ok := statusByKind[kind]
		if !ok {
			t.Fatalf("statusByKind has no entry for kind %d", kind)
		}

		if got, want := resultFromStatus(status), outcome.FromKind(kind); got != want {
			t.Fatalf("kind %d: resultFromStatus(%d) = %v, want %v", kind, status, got, want)
		}
	}
}

func TestLogHTTPErrorUsesLevelForZeroResult(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		result  outcome.Result
		status  int
		message string
		level   string
	}{
		{
			"zero value is an error",
			outcome.Result{},
			http.StatusInternalServerError,
			"http request failed",
			"ERROR",
		},
		{"error", outcome.Error(), http.StatusInternalServerError, "http request failed", "ERROR"},
		{"denied", outcome.Denied(), http.StatusForbidden, "http request rejected", "WARN"},
		{"rejected", outcome.Rejected(), http.StatusConflict, "http request rejected", "WARN"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var output bytes.Buffer

			logger := slog.New(slog.NewJSONHandler(&output, nil))
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/x", nil)

			logHTTPError(logger, request, test.status, "test.code", test.result, nil)

			var line map[string]any

			err := json.Unmarshal(output.Bytes(), &line)
			if err != nil {
				t.Fatal(err)
			}

			if line["msg"] != test.message || line["level"] != test.level {
				t.Fatalf(
					"msg = %v level = %v, want %q %q",
					line["msg"],
					line["level"],
					test.message,
					test.level,
				)
			}
		})
	}
}
