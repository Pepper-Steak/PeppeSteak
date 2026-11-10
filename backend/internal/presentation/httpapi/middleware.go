package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
)

// SessionCookieName carries the session. The __Host- prefix makes browsers refuse a cookie that
// another subdomain tries to set, which matters because tenant apps share our registrable domain (D-17).
const SessionCookieName = "__Host-session"

const maxBodyBytes = 1 << 20

var errInvalidJSONDocument = errors.New("request body is not one valid JSON value")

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

func limitAndValidateJSONBody(logger *slog.Logger) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
			defer func() { _ = body.Close() }()

			contents, err := io.ReadAll(body)
			if err != nil {
				var tooLarge *http.MaxBytesError
				if errors.As(err, &tooLarge) {
					writeProblem(
						w,
						logger,
						http.StatusRequestEntityTooLarge,
						"request.body_too_large",
						"request body exceeds the 1 MiB limit",
						nil,
					)

					return
				}

				handleRequestError(logger)(w, r, err)

				return
			}

			r.Body = io.NopCloser(bytes.NewReader(contents))
			if len(contents) == 0 {
				next.ServeHTTP(w, r)

				return
			}

			validationErr := validateSingleJSONValue(contents)
			if validationErr != nil {
				handleRequestError(logger)(w, r, validationErr)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func validateSingleJSONValue(contents []byte) error {
	if !json.Valid(contents) {
		return errInvalidJSONDocument
	}

	return nil
}

// requireSameOrigin rejects state-changing requests that do not come from our own page (D-17).
// Origin must equal the UI origin exactly and Sec-Fetch-Site must be same-origin;
// same-site is refused because tenant apps on sibling subdomains are same-site.
func requireSameOrigin(
	allowedOrigin string,
	auditLogger identity.AuditLogger,
	logger *slog.Logger,
) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)

				return
			default:
			}

			reason := ""
			if r.Header.Get("Origin") != allowedOrigin {
				reason = "csrf.origin_mismatch"
			} else if r.Header.Get("Sec-Fetch-Site") != "same-origin" {
				reason = "csrf.fetch_site_mismatch"
			}

			if reason != "" {
				recordSecurityDecision(r, auditLogger, "csrf.denied", "denied", reason)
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
func authenticate(
	authenticator identity.SessionAuthenticator,
	auditLogger identity.AuditLogger,
	logger *slog.Logger,
) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || cookie.Value == "" {
				handleResponseError(logger)(w, r, apperror.Unauthenticated())

				return
			}

			principal, err := authenticator.Authenticate(r.Context(), cookie.Value)
			if err != nil {
				action, result, reason := authenticationFailure(err)
				recordSecurityDecision(r, auditLogger, action, result, reason)
				handleResponseError(logger)(w, r, err)

				return
			}

			next.ServeHTTP(w, r.WithContext(identity.WithPrincipal(r.Context(), principal)))
		})
	}
}

func authenticationFailure(err error) (action, result, reason string) {
	if appErr, ok := apperror.As(err); ok && appErr.Kind == apperror.KindUnauthenticated {
		return "auth.denied", "denied", "auth.invalid_session"
	}

	return "auth.failure", "error", "auth.verification_failed"
}

func recordSecurityDecision(
	r *http.Request,
	auditLogger identity.AuditLogger,
	action, result, reason string,
) {
	principal, _ := identity.PrincipalFromContext(r.Context())
	event := identity.AuditEvent{
		OccurredAt: time.Now().UTC(),
		RequestID:  requestIDFromContext(r.Context()),
		ActorID:    principal.UserID,
		SourceIP:   sourceIPFromContext(r.Context()),
		Method:     r.Method,
		Action:     action,
		Target:     identity.TruncateAuditTarget(r.URL.Path),
		Result:     result,
		Reason:     reason,
	}

	if auditLogger != nil {
		auditLogger.Record(r.Context(), event)
	}
}
