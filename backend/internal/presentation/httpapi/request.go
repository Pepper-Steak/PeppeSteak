package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
)

const requestIDHeader = "X-Request-ID"

// Values of "result" in request logs and audit records.
const (
	resultSuccess  = "success"
	resultRejected = "rejected"
	resultDenied   = "denied"
	resultError    = "error"
)

type (
	requestIDContextKey struct{}
	sourceIPContextKey  struct{}
)

func withRequestID(logger *slog.Logger) middleware {
	return func(next http.Handler) http.Handler {
		var fallbackRequestID atomic.Uint64

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID, err := newRequestID()
			if err != nil {
				logger.ErrorContext(r.Context(), "generate request ID", slog.Any("error", err))

				requestID = fmt.Sprintf(
					"fallback-%d-%d",
					time.Now().UTC().UnixNano(),
					fallbackRequestID.Add(1),
				)
			}

			w.Header().Set(requestIDHeader, requestID)
			ctx := context.WithValue(r.Context(), requestIDContextKey{}, requestID)
			ctx = identity.WithAuditMetadata(ctx, identity.AuditMetadata{
				RequestID: requestID,
				SourceIP:  "",
				Method:    r.Method,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func withSourceIP(trustedProxies []netip.Prefix) middleware {
	proxies := append([]netip.Prefix(nil), trustedProxies...)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientIP := sourceIP(
				r.RemoteAddr,
				strings.Join(r.Header.Values("X-Forwarded-For"), ","),
				proxies,
			)
			ctx := context.WithValue(r.Context(), sourceIPContextKey{}, clientIP)
			metadata := identity.AuditMetadataFromContext(ctx)
			metadata.SourceIP = clientIP
			ctx = identity.WithAuditMetadata(ctx, metadata)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func logRequest(logger *slog.Logger) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			response := &statusRecorder{ResponseWriter: w, status: 0}
			next.ServeHTTP(response, r)

			status := response.status
			if status == 0 {
				status = http.StatusOK
			}

			result := resultSuccess
			if status >= http.StatusInternalServerError {
				result = resultError
			} else if status >= http.StatusBadRequest {
				result = resultRejected
			}

			principal, _ := identity.PrincipalFromContext(r.Context())
			logger.InfoContext(
				r.Context(),
				"http request",
				slog.String("request_id", requestIDFromContext(r.Context())),
				slog.String("user_id", principal.UserID),
				slog.String("source_ip", sourceIPFromContext(r.Context())),
				slog.String("method", r.Method),
				slog.String("path", identity.TruncateAuditTarget(r.URL.Path)),
				slog.Int("status", status),
				slog.String("result", result),
			)
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter

	status int
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.status != 0 {
		return
	}

	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(contents []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}

	written, err := w.ResponseWriter.Write(contents)
	if err != nil {
		return written, fmt.Errorf("write response body: %w", err)
	}

	return written, nil
}

func (w *statusRecorder) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func newRequestID() (string, error) {
	var value [16]byte

	_, err := rand.Read(value[:])
	if err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}

	return hex.EncodeToString(value[:]), nil
}

func requestIDFromContext(ctx context.Context) string {
	requestID, ok := ctx.Value(requestIDContextKey{}).(string)
	if !ok {
		return ""
	}

	return requestID
}

func sourceIP(remoteAddr, forwardedFor string, trustedProxies []netip.Prefix) string {
	remoteAddress, err := remoteIP(remoteAddr)
	if err != nil {
		return ""
	}

	for _, trustedProxy := range trustedProxies {
		if trustedProxy.Contains(remoteAddress) {
			forwardedIP := forwardedClientIP(forwardedFor)
			if forwardedIP.IsValid() {
				return forwardedIP.String()
			}

			break
		}
	}

	return remoteAddress.String()
}

func remoteIP(remoteAddr string) (netip.Addr, error) {
	addressPort, err := netip.ParseAddrPort(remoteAddr)
	if err == nil {
		return addressPort.Addr().Unmap(), nil
	}

	address, err := netip.ParseAddr(remoteAddr)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("parse remote address: %w", err)
	}

	return address.Unmap(), nil
}

func forwardedClientIP(forwardedFor string) netip.Addr {
	if forwardedFor == "" {
		return netip.Addr{}
	}

	// Caddy appends the address it received; earlier values may have come from the client.
	values := strings.Split(forwardedFor, ",")

	address, err := netip.ParseAddr(strings.TrimSpace(values[len(values)-1]))
	if err != nil {
		return netip.Addr{}
	}

	return address.Unmap()
}

func sourceIPFromContext(ctx context.Context) string {
	address, ok := ctx.Value(sourceIPContextKey{}).(string)
	if !ok {
		return ""
	}

	return address
}
