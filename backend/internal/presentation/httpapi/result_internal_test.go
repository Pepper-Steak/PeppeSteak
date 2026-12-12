package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httprequest"
)

// すべての Kind で、Kind から status を経由した result と Kind から直接決めた result が一致する。
func TestResultFromStatusMatchesResultFromKind(t *testing.T) {
	t.Parallel()

	// statusByKind に全 Kind があることは exhaustive の mapliteral が保つ。
	for kind, status := range statusByKind {
		t.Run(fmt.Sprintf("kind_%d_status_%d", kind, status), func(t *testing.T) {
			t.Parallel()

			got := httprequest.ResultFromStatus(status)

			want := outcome.FromKind(kind)
			if got != want {
				t.Fatalf("kind %d: ResultFromStatus(%d) = %v, want %v", kind, status, got, want)
			}
		})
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
