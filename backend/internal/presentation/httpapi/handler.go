// Package httpapi assembles the HTTP API: routing from the OpenAPI contract, then
// body limit, CSRF check and session login in front of every operation.
package httpapi

import (
	"fmt"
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

// NewHandler returns the handler for everything under /api/v1/. It fails when the embedded
// OpenAPI document cannot be loaded, so the process does not start with a broken contract.
func NewHandler(cfg Config) (http.Handler, error) {
	validator, err := newRequestBodyValidator()
	if err != nil {
		return nil, fmt.Errorf("load OpenAPI request validator: %w", err)
	}

	middlewares := []openapi.StrictMiddlewareFunc{requireLinkedUser}
	strict := openapi.NewStrictHandlerWithOptions(
		cfg.Server,
		middlewares,
		openapi.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  handleRequestError(cfg.Logger),
			ResponseErrorHandlerFunc: handleResponseError(cfg.Logger),
		},
	)

	routes := http.NewServeMux()
	openapi.HandlerWithOptions(strict, openapi.StdHTTPServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       routes,
		Middlewares:      nil,
		ErrorHandlerFunc: handleRequestError(cfg.Logger),
	})
	routeHandler := withRouteProblemErrors(routes, cfg.Logger)

	// Checks run in this order: cache policy, login, CSRF, body size and JSON. Unknown paths under
	// /api/v1/ also need a session with a user, so callers without one learn nothing about the routes.
	// The access log wraps login so that rejected requests are logged too, and a panic becomes a
	// logged 500 inside it.
	protected := chain(routeHandler,
		httprequest.WithRequestID(),
		httprequest.WithSourceIP(cfg.TrustedProxies),
		httprequest.LogAccess(cfg.Logger),
		recoverPanics(cfg.Logger),
		withAuditMetadata,
		secureResponseHeaders,
		authenticate(cfg.Authenticator, cfg.Logger),
		requireSameOrigin(cfg.AllowedOrigin, cfg.AuditLogger, cfg.Logger),
		limitAndValidateJSONBody(validator, cfg.Logger),
	)

	root := http.NewServeMux()
	root.Handle("/api/v1/", protected)

	return root, nil
}
