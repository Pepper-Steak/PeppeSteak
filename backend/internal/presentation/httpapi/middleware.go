package httpapi

import (
	"log/slog"
	"net/http"
	"slices"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
)

// SessionCookieName carries the session. The __Host- prefix makes browsers refuse a cookie that
// another subdomain tries to set, which matters because tenant apps share our registrable domain (D-17).
const SessionCookieName = "__Host-session"

const maxBodyBytes = 1 << 20

type middleware func(http.Handler) http.Handler

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// chain applies middlewares so that the first one is the outermost.
func chain(handler http.Handler, middlewares ...middleware) http.Handler {
	for _, wrap := range slices.Backward(middlewares) {
		handler = wrap(handler)
	}

	return handler
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

// requireSameOrigin rejects state-changing requests that do not come from our own page (D-17).
// Origin must equal the UI origin exactly and Sec-Fetch-Site must be same-origin;
// same-site is refused because tenant apps on sibling subdomains are same-site.
func requireSameOrigin(allowedOrigin string, logger *slog.Logger) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)

				return
			default:
			}

			if r.Header.Get("Origin") != allowedOrigin ||
				r.Header.Get("Sec-Fetch-Site") != "same-origin" {
				writeProblem(
					w,
					logger,
					http.StatusForbidden,
					"request.cross_origin",
					"cross-origin requests are not allowed",
					nil,
				)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// authenticate resolves the session cookie and puts the caller into the request context.
func authenticate(authenticator identity.SessionAuthenticator, logger *slog.Logger) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || cookie.Value == "" {
				handleResponseError(logger)(w, r, apperror.Unauthenticated())

				return
			}

			principal, err := authenticator.Authenticate(r.Context(), cookie.Value)
			if err != nil {
				handleResponseError(logger)(w, r, err)

				return
			}

			next.ServeHTTP(w, r.WithContext(identity.WithPrincipal(r.Context(), principal)))
		})
	}
}
