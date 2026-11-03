package httpapi

import (
	"log/slog"
	"net/http"
)

// withRouteProblemErrors converts the ServeMux's own 404 and 405 responses to the API error
// format. The generated operation handlers use their configured error handler directly.
func withRouteProblemErrors(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := &routeErrorResponseWriter{ResponseWriter: w}
		next.ServeHTTP(response, r)
		if response.status == 0 {
			return
		}

		code := "route.not_found"
		detail := "the requested endpoint does not exist"
		if response.status == http.StatusMethodNotAllowed {
			code = "route.method_not_allowed"
			detail = "the method is not allowed for this endpoint"
		}
		logHTTPError(logger, r, response.status, code, "rejected", nil)
		writeProblem(w, logger, response.status, code, detail, nil)
	})
}

type routeErrorResponseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *routeErrorResponseWriter) WriteHeader(status int) {
	if w.status != 0 || w.wroteHeader {
		return
	}
	if (status == http.StatusNotFound || status == http.StatusMethodNotAllowed) &&
		w.Header().Get("Content-Type") != problemContentType {
		w.status = status
		return
	}
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *routeErrorResponseWriter) Write(body []byte) (int, error) {
	if w.status != 0 {
		return len(body), nil
	}
	w.wroteHeader = true
	return w.ResponseWriter.Write(body)
}

// Unwrap lets http.ResponseController reach the original writer when needed.
func (w *routeErrorResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
