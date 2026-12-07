package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"
	"strings"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
)

type sourceIPContextKey struct{}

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
