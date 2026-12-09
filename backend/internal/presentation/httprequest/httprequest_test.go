package httprequest_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httprequest"
)

func TestMiddlewaresPutRequestIDAndSourceIPInContextHeaderAndAccessLog(t *testing.T) {
	t.Parallel()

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

			var (
				logs         bytes.Buffer
				seenID       string
				seenSourceIP string
			)

			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seenID = httprequest.RequestID(r.Context())
				seenSourceIP = httprequest.SourceIP(r.Context())

				http.NotFound(w, r)
			})
			trusted := []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}
			handler := httprequest.WithRequestID(logger)(
				httprequest.WithSourceIP(trusted)(httprequest.LogAccess(logger)(inner)),
			)

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", http.NoBody)
			req.RemoteAddr = test.remoteAddr
			req.Header.Set("X-Forwarded-For", test.forwardedFor)

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			requestID := rec.Header().Get(httprequest.RequestIDHeader)
			if requestID == "" || seenID != requestID || seenSourceIP != test.wantIP {
				t.Fatalf("header ID = %q, context ID = %q, source IP = %q, want %q",
					requestID, seenID, seenSourceIP, test.wantIP)
			}

			var record map[string]any

			err := json.Unmarshal([]byte(strings.TrimSpace(logs.String())), &record)
			if err != nil {
				t.Fatalf("want one JSON access log: %v: %q", err, logs.String())
			}

			want := map[string]any{
				"msg":        "http request",
				"level":      "WARN",
				"result":     "rejected",
				"request_id": requestID,
				"user_id":    "",
				"source_ip":  test.wantIP,
				"path":       "/x",
				"status":     float64(http.StatusNotFound),
			}
			for key, value := range want {
				if record[key] != value {
					t.Errorf("log %s = %v, want %v", key, record[key], value)
				}
			}
		})
	}
}

func TestContextValuesAreEmptyOutsideTheMiddlewares(t *testing.T) {
	t.Parallel()

	if got := httprequest.RequestID(t.Context()); got != "" {
		t.Errorf("RequestID = %q, want empty", got)
	}

	if got := httprequest.SourceIP(t.Context()); got != "" {
		t.Errorf("SourceIP = %q, want empty", got)
	}
}
