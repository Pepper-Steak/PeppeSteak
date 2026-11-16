package httpapi

import (
	"context"

	identityhandler "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// Server implements openapi.StrictServerInterface. Operations without a handler fall
// through to the embedded Unimplemented and answer 501. To add an operation, add a
// forwarding method below; the method set of the context handler is the real work.
type Server struct {
	openapi.Unimplemented

	identity *identityhandler.Handler
}

// NewServer collects the context handlers.
func NewServer(identity *identityhandler.Handler) Server {
	return Server{Unimplemented: openapi.Unimplemented{}, identity: identity}
}

// GetMe forwards to the identity handler.
func (s Server) GetMe(
	ctx context.Context,
	request openapi.GetMeRequestObject,
) (openapi.GetMeResponseObject, error) {
	return s.identity.GetMe(ctx, request)
}

// ListSSHKeys forwards to the identity handler.
func (s Server) ListSSHKeys(
	ctx context.Context,
	request openapi.ListSSHKeysRequestObject,
) (openapi.ListSSHKeysResponseObject, error) {
	return s.identity.ListSSHKeys(ctx, request)
}

// RegisterSSHKey forwards to the identity handler.
func (s Server) RegisterSSHKey(
	ctx context.Context,
	request openapi.RegisterSSHKeyRequestObject,
) (openapi.RegisterSSHKeyResponseObject, error) {
	return s.identity.RegisterSSHKey(ctx, request)
}

// DeleteSSHKey forwards to the identity handler.
func (s Server) DeleteSSHKey(
	ctx context.Context,
	request openapi.DeleteSSHKeyRequestObject,
) (openapi.DeleteSSHKeyResponseObject, error) {
	return s.identity.DeleteSSHKey(ctx, request)
}
