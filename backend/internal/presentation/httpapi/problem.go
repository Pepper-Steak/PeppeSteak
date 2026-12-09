package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const problemContentType = "application/problem+json"

// statusByKind is the single place that decides which HTTP status each error kind gets.
// docs/architecture/api.md explains the choices.
var statusByKind = map[apperror.Kind]int{ //nolint:gochecknoglobals // read-only lookup table
	apperror.KindInvalid:            http.StatusUnprocessableEntity,
	apperror.KindUnauthenticated:    http.StatusUnauthorized,
	apperror.KindForbidden:          http.StatusForbidden,
	apperror.KindNotFound:           http.StatusNotFound,
	apperror.KindConflict:           http.StatusConflict,
	apperror.KindUnavailable:        http.StatusNotImplemented,
	apperror.KindGone:               http.StatusGone,
	apperror.KindServiceUnavailable: http.StatusServiceUnavailable,
}

// resultFromStatus は HTTP status から result を決める。
// Kind から決める outcome.FromKind と、statusByKind を介した結果が一致することをテストで確かめる。
func resultFromStatus(status int) outcome.Result {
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

// writeProblem writes an RFC 9457 response. Frontend code switches on Code, not on the text.
func writeProblem(
	w http.ResponseWriter,
	logger *slog.Logger,
	status int,
	code, detail string,
	fieldErrors []openapi.FieldError,
) {
	problem := openapi.Problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Code:   code,
		Detail: &detail,
		Errors: nil,
	}

	if len(fieldErrors) > 0 {
		problem.Errors = &fieldErrors
	}

	w.Header().Set("Content-Type", problemContentType)
	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(problem)
	if err != nil {
		logger.Error("write problem response", slog.Any("error", err))
	}
}

// handleResponseError turns an error returned by a handler into a problem response.
// Unknown errors are logged and shown as an opaque 500 so internals never leak.
func handleResponseError(logger *slog.Logger) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		if errors.Is(err, openapi.ErrNotImplemented) {
			logHTTPError(
				logger,
				r,
				http.StatusNotImplemented,
				"api.not_implemented",
				outcome.Error(),
				err,
			)
			writeProblem(
				w,
				logger,
				http.StatusNotImplemented,
				"api.not_implemented",
				"this operation is not implemented yet",
				nil,
			)

			return
		}

		if appErr, ok := apperror.As(err); ok {
			status, known := statusByKind[appErr.Kind]
			if !known {
				status = http.StatusInternalServerError
			}

			logHTTPError(logger, r, status, appErr.Code, resultFromStatus(status), err)

			var fieldErrors []openapi.FieldError

			if appErr.Field != "" {
				message := appErr.Message
				fieldErrors = []openapi.FieldError{
					{Field: appErr.Field, Code: appErr.Code, Message: &message},
				}
			}

			writeProblem(w, logger, status, appErr.Code, appErr.Message, fieldErrors)

			return
		}

		logHTTPError(logger, r, http.StatusInternalServerError, "internal", outcome.Error(), err)
		writeProblem(w, logger, http.StatusInternalServerError, "internal", "internal error", nil)
	}
}

// handleRequestError answers requests the generated code could not decode: bad JSON, bad parameters.
func handleRequestError(logger *slog.Logger) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		logHTTPError(logger, r, http.StatusBadRequest, "request.malformed", outcome.Rejected(), err)
		writeProblem(
			w,
			logger,
			http.StatusBadRequest,
			"request.malformed",
			"request body or parameters are malformed",
			nil,
		)
	}
}

func logHTTPError(
	logger *slog.Logger,
	r *http.Request,
	status int,
	code string,
	result outcome.Result,
	err error,
) {
	principal, _ := identity.PrincipalFromContext(r.Context())

	attributes := []slog.Attr{
		slog.String("request_id", requestIDFromContext(r.Context())),
		slog.String("user_id", principal.UserID),
		slog.String("source_ip", sourceIPFromContext(r.Context())),
		slog.Int("status", status),
		result.Attr(),
		slog.String("error_code", code),
	}
	if status >= http.StatusInternalServerError && err != nil {
		details := internalErrorDetails(err)
		attributes = append(
			attributes,
			slog.String("error_stage", details.stage),
			slog.String("error", details.cause),
			slog.String("error_type", details.errorType),
		)
	} else if status == http.StatusBadRequest && err != nil {
		attributes = append(
			attributes,
			slog.String("error_stage", "httpapi.handleRequestError"),
			slog.String("error_type", fmt.Sprintf("%T", err)),
		)
	}

	// Level で分ける。== outcome.Error() ではゼロ値（error として扱う）を取りこぼす。
	message := "http request rejected"
	if result.Level() == slog.LevelError {
		message = "http request failed"
	}

	logger.LogAttrs(r.Context(), result.Level(), message, attributes...)
}

// errorDetails describes an internal error for the log without exposing it to the client.
type errorDetails struct {
	stage     string
	cause     string
	errorType string
}

func internalErrorDetails(err error) errorDetails {
	var stages []string

	current := err
	for {
		wrapped := errors.Unwrap(current)
		if wrapped == nil {
			break
		}

		outerMessage := current.Error()
		innerMessage := wrapped.Error()

		prefix := strings.TrimSuffix(outerMessage, ": "+innerMessage)
		if prefix != outerMessage {
			stages = append(stages, redactInternalLogValue(prefix))
		}

		current = wrapped
	}

	stage := "httpapi.handleResponseError"
	if len(stages) > 0 {
		stage = strings.Join(stages, " -> ")
	}

	return errorDetails{
		stage:     stage,
		cause:     redactInternalLogValue(current.Error()),
		errorType: fmt.Sprintf("%T", current),
	}
}

func redactInternalLogValue(value string) string {
	redactions := []struct {
		pattern *regexp.Regexp
		replace string
	}{
		{
			pattern: regexp.MustCompile(`(?i)(authorization\s*:\s*bearer\s+)[^,\s;]+`),
			replace: `${1}[redacted]`,
		},
		{
			pattern: regexp.MustCompile(`(?i)\bbearer\s+[^,\s;]+`),
			replace: `Bearer [redacted]`,
		},
		{
			pattern: regexp.MustCompile(
				`(?i)\b(cookie|set-cookie|session(?:[_ -]?validator)?|token|password|secret)\s*[:=]\s*[^,\s;]+`,
			),
			replace: `${1}=[redacted]`,
		},
	}
	for _, redaction := range redactions {
		value = redaction.pattern.ReplaceAllString(value, redaction.replace)
	}

	const maxRunes = 512

	runes := []rune(value)
	if len(runes) > maxRunes {
		value = string(runes[:maxRunes])
	}

	return value
}
