// Package httpapi assembles the HTTP API: routing from the OpenAPI contract, then
// body limit, CSRF check and session login in front of every operation.
package httpapi

import (
	"log/slog"
	"net/http"
	"net/netip"

	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httprequest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// Config holds what the API needs from the composition root.
type Config struct {
	Server        openapi.StrictServerInterface
	Authenticator identity.SessionAuthenticator
	AuditLogger   appaudit.Logger
	// TrustedProxies identifies reverse proxies allowed to set X-Forwarded-For.
	TrustedProxies []netip.Prefix
	// AllowedOrigin is the exact Origin of the management UI, e.g. https://iaas.tukushityann.net.
	AllowedOrigin string
	Logger        *slog.Logger
}

// NewHandler returns the handler for everything under /api/v1/.
func NewHandler(cfg Config) http.Handler {
	validator, err := newRequestBodyValidator()
	if err != nil {
		cfg.Logger.Error("load OpenAPI request validator", slog.Any("error", err))

		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeProblem(
				w,
				cfg.Logger,
				http.StatusInternalServerError,
				"internal",
				"internal error",
				nil,
			)
		})
	}

	strict := openapi.NewStrictHandlerWithOptions(cfg.Server, nil, openapi.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  handleRequestError(cfg.Logger),
		ResponseErrorHandlerFunc: handleResponseError(cfg.Logger),
	})

	routes := http.NewServeMux()
	openapi.HandlerWithOptions(strict, openapi.StdHTTPServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       routes,
		Middlewares:      nil,
		ErrorHandlerFunc: handleRequestError(cfg.Logger),
	})
	routeHandler := withRouteProblemErrors(routes, cfg.Logger)

	// Checks run in this order: cache policy, login, CSRF, body size and JSON. Unknown paths under
	// /api/v1/ also need a session, so unauthenticated callers learn nothing about the routes.
	protected := chain(routeHandler,
		httprequest.WithRequestID(cfg.Logger),
		httprequest.WithSourceIP(cfg.TrustedProxies),
		withAuditMetadata,
		secureResponseHeaders,
		authenticate(cfg.Authenticator, cfg.Logger),
		httprequest.LogAccess(cfg.Logger),
		requireSameOrigin(cfg.AllowedOrigin, cfg.AuditLogger, cfg.Logger),
		limitAndValidateJSONBody(validator, cfg.Logger),
	)

	root := http.NewServeMux()
	root.Handle("/api/v1/", protected)

	return root
}
