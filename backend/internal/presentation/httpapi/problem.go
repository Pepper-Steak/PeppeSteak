package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const problemContentType = "application/problem+json"

// statusByKind is the single place that decides which HTTP status each error kind gets.
// docs/architecture/api.md explains the choices.
var statusByKind = map[apperror.Kind]int{ //nolint:gochecknoglobals // read-only lookup table
	apperror.KindInvalid:         http.StatusUnprocessableEntity,
	apperror.KindUnauthenticated: http.StatusUnauthorized,
	apperror.KindForbidden:       http.StatusForbidden,
	apperror.KindNotFound:        http.StatusNotFound,
	apperror.KindConflict:        http.StatusConflict,
	apperror.KindUnavailable:     http.StatusNotImplemented,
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

		logger.ErrorContext(
			r.Context(),
			"unhandled error",
			slog.Any("error", err),
			slog.String("path", r.URL.Path),
		)
		writeProblem(w, logger, http.StatusInternalServerError, "internal", "internal error", nil)
	}
}

// handleRequestError answers requests the generated code could not decode: bad JSON, bad parameters.
func handleRequestError(logger *slog.Logger) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, _ *http.Request, err error) {
		writeProblem(w, logger, http.StatusBadRequest, "request.malformed", err.Error(), nil)
	}
}
