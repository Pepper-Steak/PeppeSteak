package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httprequest"
)

// SessionCookieName carries the session. The __Host- prefix makes browsers refuse a cookie that
// another subdomain tries to set, which matters because tenant apps share our registrable domain (D-17).
const SessionCookieName = "__Host-session"

const maxBodyBytes = 1 << 20

var errInvalidJSONDocument = errors.New("request body is not one valid JSON value")

type middleware func(http.Handler) http.Handler

func secureResponseHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// withAuditMetadata passes the request ID, source IP and method to use cases that record audit events.
// It must run after httprequest.WithRequestID and httprequest.WithSourceIP.
func withAuditMetadata(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := appaudit.WithMetadata(r.Context(), appaudit.Metadata{
			RequestID: httprequest.RequestID(r.Context()),
			SourceIP:  httprequest.SourceIP(r.Context()),
			Method:    r.Method,
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// chain applies middlewares so that the first one is the outermost.
func chain(handler http.Handler, middlewares ...middleware) http.Handler {
	for _, wrap := range slices.Backward(middlewares) {
		handler = wrap(handler)
	}

	return handler
}

func limitAndValidateJSONBody(validator *requestBodyValidator, logger *slog.Logger) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
			defer func() { _ = body.Close() }()

			contents, err := io.ReadAll(body)
			if err != nil {
				writeBodyReadError(w, r, logger, err)

				return
			}

			r.Body = io.NopCloser(bytes.NewReader(contents))
			if len(contents) == 0 {
				next.ServeHTTP(w, r)

				return
			}

			validationErr := validateSingleJSONValue(contents)
			if validationErr != nil {
				writeJSONValidationError(w, r, logger, validationErr)

				return
			}

			requestValidationErr := validator.validate(r, contents)
			if requestValidationErr != nil {
				writeJSONValidationError(w, r, logger, requestValidationErr)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func writeBodyReadError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	_, tooLarge := errors.AsType[*http.MaxBytesError](err)
	if tooLarge {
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
	auditLogger appaudit.Logger,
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
				recordSecurityDecision(r, auditLogger, securityDecision{
					action: "csrf.denied",
					result: outcome.Denied(),
					reason: reason,
				})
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
	logger *slog.Logger,
) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || cookie.Value == "" {
				handleResponseError(logger)(w, r, apperror.Unauthenticated())

				return
			}

			ctx, err := authenticateSession(r.Context(), r.URL.Path, authenticator, cookie.Value)
			if err != nil {
				logAuthenticationFailure(r, logger, err)
				handleResponseError(logger)(w, r, err)

				return
			}

			principal, _ := appactor.PrincipalFromContext(ctx)
			httprequest.SetUserID(ctx, principal.UserID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func logAuthenticationFailure(r *http.Request, logger *slog.Logger, err error) {
	result := outcome.Error()
	reason := "auth.verification_failed"

	appErr, ok := apperror.As(err)
	if ok && appErr.Kind == apperror.KindUnauthenticated {
		result = outcome.Denied()
		reason = "auth.invalid_session"
	}

	logger.LogAttrs(
		r.Context(),
		result.Level(),
		"session authentication failed",
		slog.String("request_id", httprequest.RequestID(r.Context())),
		slog.String("user_id", ""),
		slog.String("source_ip", httprequest.SourceIP(r.Context())),
		slog.String("method", r.Method),
		slog.String("path", appaudit.TruncateTarget(r.URL.Path)),
		result.Attr(),
		slog.String("reason", reason),
	)
}

// recoverPanics turns a panic in a handler into a logged 500 problem response, so one faulty
// request neither drops the connection silently nor loses the request ID in the log.
// http.ErrAbortHandler keeps its meaning of aborting the response.
func recoverPanics(logger *slog.Logger) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			response := &startedResponseWriter{ResponseWriter: w, started: false}

			defer func(request *http.Request) {
				recovered := recover()
				if recovered != nil {
					respondToPanic(response, request, logger, recovered)
				}
			}(r)

			next.ServeHTTP(response, r)
		})
	}
}

// respondToPanic logs a recovered panic and answers 500. When the response has already started,
// it aborts the response with http.ErrAbortHandler so that net/http drops the connection and the
// client does not take a truncated body as complete.
func respondToPanic(
	w *startedResponseWriter,
	r *http.Request,
	logger *slog.Logger,
	recovered any,
) {
	abort, ok := recovered.(error)
	if ok && errors.Is(abort, http.ErrAbortHandler) {
		panic(recovered)
	}

	result := outcome.Error()
	logger.LogAttrs(
		r.Context(),
		result.Level(),
		"http handler panicked",
		slog.String("request_id", httprequest.RequestID(r.Context())),
		slog.String("user_id", httprequest.UserID(r.Context())),
		slog.String("source_ip", httprequest.SourceIP(r.Context())),
		slog.String("method", r.Method),
		slog.String("path", appaudit.TruncateTarget(r.URL.Path)),
		result.Attr(),
		slog.String("panic", fmt.Sprint(recovered)),
		slog.String("stack", string(debug.Stack())),
	)

	if w.started {
		panic(http.ErrAbortHandler)
	}

	writeProblem(
		w.ResponseWriter,
		logger,
		http.StatusInternalServerError,
		"internal",
		"internal error",
		nil,
	)
}

// startedResponseWriter remembers whether the response has started, so a recovered panic
// writes the problem only when nothing has been sent yet.
type startedResponseWriter struct {
	http.ResponseWriter

	started bool
}

func (w *startedResponseWriter) WriteHeader(status int) {
	w.started = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *startedResponseWriter) Write(body []byte) (int, error) {
	w.started = true

	written, err := w.ResponseWriter.Write(body)
	if err != nil {
		return written, fmt.Errorf("write response body: %w", err)
	}

	return written, nil
}

// Unwrap lets http.ResponseController reach the original writer when needed.
func (w *startedResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// securityDecision is the outcome of a security check that goes to the audit record.
type securityDecision struct {
	action string
	result outcome.Result
	reason string
}

func recordSecurityDecision(
	r *http.Request,
	auditLogger appaudit.Logger,
	decision securityDecision,
) {
	principal, _ := appactor.PrincipalFromContext(r.Context())
	event := appaudit.Event{
		OccurredAt: time.Now().UTC(),
		RequestID:  httprequest.RequestID(r.Context()),
		ActorID:    principal.UserID,
		SourceIP:   httprequest.SourceIP(r.Context()),
		Method:     r.Method,
		Action:     decision.action,
		Target:     appaudit.TruncateTarget(r.URL.Path),
		Result:     decision.result,
		Reason:     decision.reason,
	}

	if auditLogger != nil {
		auditLogger.Record(r.Context(), &event)
	}
}
