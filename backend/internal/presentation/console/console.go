// Package console serves the management UI that is built by Vite and embedded in the binary.
package console

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httprequest"
)

// webFiles holds the Vite build output (web/dist). The .gitkeep file keeps the pattern valid
// when the frontend has not been built.
//
//go:embed all:web
var webFiles embed.FS

const (
	// routePrefix is the URL prefix under which the handler is mounted.
	routePrefix = "/console/"
	// indexName is the single-page application entry point.
	indexName = "index.html"
	// assetsPrefix is the directory of content-hashed bundle files emitted by Vite.
	assetsPrefix = "assets/"

	contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; " +
		"img-src 'self' data: https://avatars.githubusercontent.com; " +
		"font-src 'self'; connect-src 'self'; object-src 'none'; " +
		"base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	cacheImmutable  = "public, max-age=31536000, immutable"
	cacheRevalidate = "no-cache"

	// permissionsPolicy turns off browser features that the console does not use.
	// Clipboard is left on because the console copies SSH config snippets.
	permissionsPolicy = "accelerometer=(), camera=(), geolocation=(), gyroscope=(), " +
		"magnetometer=(), microphone=(), payment=(), usb=()"

	// etagBytes is the number of SHA-256 bytes kept in an ETag.
	etagBytes = 16
)

// NotBuiltMessage tells how to build the console. It is the body of the 503 response
// and the startup warning, so the hint is written in one place.
const NotBuiltMessage = "the management console is not built; run pnpm run build before running the backend"

// Files returns the embedded build output rooted at the Vite output directory.
// When the frontend has not been built the result is empty; use Built to detect that.
func Files() (fs.FS, error) {
	files, err := fs.Sub(webFiles, "web/dist")
	if err != nil {
		return nil, fmt.Errorf("open embedded console files: %w", err)
	}

	return files, nil
}

// Built reports whether files contains the console entry point.
func Built(files fs.FS) bool {
	info, err := fs.Stat(files, indexName)

	return err == nil && info.Mode().IsRegular()
}

// NewHandler serves the console under /console/. Existing files are served as they are,
// unknown paths fall back to index.html for client-side routing, except below assets/.
// Failures to read a file that exists are logged to logger.
func NewHandler(files fs.FS, logger *slog.Logger) http.Handler {
	return handler{files: files, logger: logger, built: Built(files), etags: computeETags(files)}
}

type handler struct {
	files  fs.FS
	logger *slog.Logger
	// built is decided once in NewHandler because the embedded files never change.
	built bool
	etags map[string]string
}

// computeETags returns a strong ETag for every regular file in files.
// A file that cannot be hashed gets no ETag.
func computeETags(files fs.FS) map[string]string {
	etags := map[string]string{}

	// The callback never returns an error, so WalkDir cannot fail: unreadable entries are skipped.
	_ = fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, _ error) error {
		if entry == nil || !entry.Type().IsRegular() {
			return nil
		}

		content, readErr := fs.ReadFile(files, name)
		if readErr == nil {
			sum := sha256.Sum256(content)
			etags[name] = `"` + hex.EncodeToString(sum[:etagBytes]) + `"`
		}

		return nil
	})

	return etags
}

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setSecurityHeaders(w)

	name, ok := fileName(r.URL.Path)

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.Header().Set("Cache-Control", cacheRevalidate)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)

		return
	}

	if !h.built {
		w.Header().Set("Cache-Control", cacheRevalidate)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)

		if r.Method != http.MethodHead {
			_, _ = io.WriteString(w, NotBuiltMessage+"\n")
		}

		return
	}

	if ok && name != "" && h.isFile(name) {
		h.serve(w, r, name)

		return
	}

	if !ok || name == strings.TrimSuffix(assetsPrefix, "/") ||
		strings.HasPrefix(name, assetsPrefix) {
		w.Header().Set("Cache-Control", cacheRevalidate)
		http.NotFound(w, r)

		return
	}

	h.serve(w, r, indexName)
}

// fileName maps a request path to a file name relative to the build root.
// It returns false when the path cannot name a file inside the root.
func fileName(requestPath string) (string, bool) {
	rest, found := strings.CutPrefix(requestPath, routePrefix)
	if !found {
		return "", false
	}

	if rest == "" {
		return "", true
	}

	cleaned := path.Clean(rest)
	if cleaned == "." {
		return "", true
	}

	if !fs.ValidPath(cleaned) {
		return "", false
	}

	return cleaned, true
}

func (h handler) isFile(name string) bool {
	info, err := fs.Stat(h.files, name)

	return err == nil && info.Mode().IsRegular()
}

// contentType fixes the Content-Type of known extensions so that the result does not
// depend on the platform's MIME database. It returns false for other extensions.
func contentType(name string) (string, bool) {
	switch strings.ToLower(path.Ext(name)) {
	case ".html":
		return "text/html; charset=utf-8", true
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8", true
	case ".css":
		return "text/css; charset=utf-8", true
	case ".json", ".map":
		return "application/json", true
	case ".svg":
		return "image/svg+xml", true
	case ".png":
		return "image/png", true
	case ".ico":
		return "image/x-icon", true
	case ".webp":
		return "image/webp", true
	case ".woff2":
		return "font/woff2", true
	case ".woff":
		return "font/woff", true
	case ".txt":
		return "text/plain; charset=utf-8", true
	default:
		return "", false
	}
}

func (h handler) serve(w http.ResponseWriter, r *http.Request, name string) {
	file, err := h.files.Open(name)
	if err != nil {
		h.fail(w, r, name, err)

		return
	}

	defer file.Close() //nolint:errcheck // read-only embedded file; nothing useful to do on failure

	info, err := file.Stat()
	if err != nil {
		h.fail(w, r, name, err)

		return
	}

	content, seekable := file.(io.ReadSeeker)
	if !seekable {
		h.fail(w, r, name, errNotSeekable)

		return
	}

	if strings.HasPrefix(name, assetsPrefix) {
		w.Header().Set("Cache-Control", cacheImmutable)
	} else {
		w.Header().Set("Cache-Control", cacheRevalidate)
	}

	typeName, known := contentType(name)
	if known {
		w.Header().Set("Content-Type", typeName)
	}

	etag, hashed := h.etags[name]
	if hashed {
		w.Header().Set("ETag", etag)
	}

	http.ServeContent(w, r, name, info.ModTime(), content)
}

var errNotSeekable = errors.New("file does not implement io.Seeker")

// fail logs a file read failure and answers 500. request_id and source_ip come from the
// httprequest middleware that the composition root puts in front of the handler.
// The console is served without a session, so user_id is always empty.
func (h handler) fail(w http.ResponseWriter, r *http.Request, name string, err error) {
	result := outcome.Error()
	h.logger.LogAttrs(
		r.Context(),
		result.Level(),
		"serve console file",
		slog.String("request_id", httprequest.RequestID(r.Context())),
		slog.String("user_id", ""),
		slog.String("source_ip", httprequest.SourceIP(r.Context())),
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		result.Attr(),
		slog.String("file", name),
		slog.Any("error", err),
	)
	http.Error(
		w,
		http.StatusText(http.StatusInternalServerError),
		http.StatusInternalServerError,
	)
}

func setSecurityHeaders(w http.ResponseWriter) {
	header := w.Header()
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Referrer-Policy", "same-origin")
	header.Set("Content-Security-Policy", contentSecurityPolicy)
	// Login uses full-page redirects, not popups (D-77), so isolating the window is safe.
	header.Set("Cross-Origin-Opener-Policy", "same-origin")
	// Not same-site: published apps of borrowers live on sibling subdomains of the same site (D-17).
	header.Set("Cross-Origin-Resource-Policy", "same-origin")
	header.Set("Permissions-Policy", permissionsPolicy)
	header.Set("X-Robots-Tag", "noindex, nofollow")
}
