package publication

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

// UnavailableEndpoints は公開サービスの一覧を読む adapter をつなぐまで組み立てで渡す。
type UnavailableEndpoints struct{}

// ListEndpoints は 501 を返す。
func (UnavailableEndpoints) ListEndpoints(
	context.Context,
	appactor.BorrowerReference,
) ([]domain.Endpoint, error) {
	return nil, endpointInventoryUnavailable()
}

// FindEndpoint は 501 を返す。
func (UnavailableEndpoints) FindEndpoint(
	context.Context,
	domain.EndpointID,
) (OwnedEndpoint, error) {
	return OwnedEndpoint{}, endpointInventoryUnavailable()
}

// UnavailablePublicNames は公開名の一覧を読む adapter をつなぐまで組み立てで渡す。
type UnavailablePublicNames struct{}

// ListPublicNames は 501 を返す。
func (UnavailablePublicNames) ListPublicNames(
	context.Context,
	appactor.BorrowerReference,
) ([]domain.PublicName, error) {
	return nil, apperror.NotImplemented("public name inventory is unavailable")
}
