// Package httprequest gives every HTTP entry point the same request ID, source IP and access log.
// Both the API (/api/v1/) and the console (/console/) use it, so their logs can be joined by
// request_id and source_ip.
package httprequest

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

	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

// RequestIDHeader is the response header that carries the request ID.
const RequestIDHeader = "X-Request-ID"

type (
	requestIDContextKey   struct{}
	sourceIPContextKey    struct{}
	accessEntryContextKey struct{}
)

// accessEntry collects what inner handlers learn about the request for its access log line.
type accessEntry struct {
	userID string
}

// WithRequestID gives each request a random ID, puts it in the context and the response header.
func WithRequestID(logger *slog.Logger) func(http.Handler) http.Handler {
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

			w.Header().Set(RequestIDHeader, requestID)
			ctx := context.WithValue(r.Context(), requestIDContextKey{}, requestID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// WithSourceIP puts the client address in the context. X-Forwarded-For is used only when the
// peer is one of trustedProxies.
func WithSourceIP(trustedProxies []netip.Prefix) func(http.Handler) http.Handler {
	proxies := append([]netip.Prefix(nil), trustedProxies...)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			address := clientAddress(
				r.RemoteAddr,
				strings.Join(r.Header.Values("X-Forwarded-For"), ","),
				proxies,
			)
			ctx := context.WithValue(r.Context(), sourceIPContextKey{}, address)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// LogAccess writes one access log line per request after the response is written, including
// requests that authentication rejected. user_id is what authentication reported through
// SetUserID; it is empty when the request was not authenticated, as for the console.
// A response aborted by a panic is logged as an error with aborted=true, and the panic continues
// so that net/http drops the connection.
func LogAccess(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			entry := &accessEntry{userID: ""}
			ctx := context.WithValue(r.Context(), accessEntryContextKey{}, entry)
			response := &statusRecorder{ResponseWriter: w, status: 0}

			defer func() {
				recovered := recover()
				if recovered != nil {
					writeAccessLine(
						logger,
						r,
						entry,
						response.written(),
						outcome.Error(),
						slog.Bool("aborted", true),
					)
					panic(recovered)
				}
			}()

			next.ServeHTTP(response, r.WithContext(ctx))

			status := response.written()
			writeAccessLine(
				logger,
				r,
				entry,
				status,
				ResultFromStatus(status),
				slog.Bool("aborted", false),
			)
		})
	}
}

func writeAccessLine(
	logger *slog.Logger,
	r *http.Request,
	entry *accessEntry,
	status int,
	result outcome.Result,
	aborted slog.Attr,
) {
	logger.LogAttrs(
		r.Context(),
		result.Level(),
		"http request",
		slog.String("request_id", RequestID(r.Context())),
		slog.String("user_id", entry.userID),
		slog.String("source_ip", SourceIP(r.Context())),
		slog.String("method", r.Method),
		slog.String("path", appaudit.TruncateTarget(r.URL.Path)),
		slog.Int("status", status),
		aborted,
		result.Attr(),
	)
}

// ResultFromStatus は HTTP status から result を決める。
// Kind から決める outcome.FromKind と、httpapi の statusByKind を介した結果が一致することを、
// httpapi のテストで確かめる。
func ResultFromStatus(status int) outcome.Result {
	switch {
	case status < http.StatusBadRequest:
		return outcome.Success()
	case status == http.StatusUnauthorized, status == http.StatusForbidden:
		return outcome.Denied()
	case status < http.StatusInternalServerError:
		// 401・403 以外の 4xx
		return outcome.Rejected()
	default:
		// 5xx 以上
		return outcome.Error()
	}
}

// SetUserID reports the authenticated user to the access log of the request.
// It does nothing outside LogAccess.
func SetUserID(ctx context.Context, userID string) {
	entry, ok := ctx.Value(accessEntryContextKey{}).(*accessEntry)
	if ok {
		entry.userID = userID
	}
}

// UserID returns the user reported by SetUserID, or "" before authentication.
func UserID(ctx context.Context) string {
	entry, ok := ctx.Value(accessEntryContextKey{}).(*accessEntry)
	if !ok {
		return ""
	}

	return entry.userID
}

// RequestID returns the ID set by WithRequestID, or "" outside of it.
func RequestID(ctx context.Context) string {
	requestID, ok := ctx.Value(requestIDContextKey{}).(string)
	if !ok {
		return ""
	}

	return requestID
}

// SourceIP returns the address set by WithSourceIP, or "" outside of it.
func SourceIP(ctx context.Context) string {
	address, ok := ctx.Value(sourceIPContextKey{}).(string)
	if !ok {
		return ""
	}

	return address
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

// written は書いた status を返す。まだ書いていなければ net/http と同じく 200 とみなす。
func (w *statusRecorder) written() int {
	if w.status == 0 {
		return http.StatusOK
	}

	return w.status
}

func newRequestID() (string, error) {
	var value [16]byte

	_, err := rand.Read(value[:])
	if err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}

	return hex.EncodeToString(value[:]), nil
}

func clientAddress(remoteAddr, forwardedFor string, trustedProxies []netip.Prefix) string {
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
