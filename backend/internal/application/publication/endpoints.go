package publication

import (
	"context"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

// EndpointReader reads persisted endpoint state, including the persisted owner.
type EndpointReader interface {
	// ListEndpoints returns only records belonging to the specified borrower.
	ListEndpoints(
		ctx context.Context,
		borrower identity.BorrowerReference,
	) ([]domain.Endpoint, error)
	// FindEndpoint reads the endpoint and its owner together, or returns NotFound.
	FindEndpoint(ctx context.Context, id domain.EndpointID) (OwnedEndpoint, error)
}

// OwnedEndpoint associates the read model with the owner resolved from storage.
type OwnedEndpoint struct {
	Endpoint domain.Endpoint
	Borrower identity.BorrowerReference
}

// EndpointView contains only the data exposed to the API.
type EndpointView struct {
	ID, PublicName, InstanceID string
	Port                       int
	DNS, Route, TLS            string
	ObservedAt                 time.Time
	ActiveOperationID          string
}

// ListEndpoints returns the endpoints of an authorized borrower.
func (q *Queries) ListEndpoints(ctx context.Context, borrowerID string) ([]EndpointView, error) {
	borrower, err := q.authorizeBorrower(ctx, borrowerID)
	if err != nil {
		return nil, err
	}

	if q.endpoints == nil {
		return nil, endpointInventoryUnavailable()
	}

	endpoints, err := q.endpoints.ListEndpoints(ctx, borrower)
	if err != nil {
		return nil, err
	}

	views := make([]EndpointView, 0, len(endpoints))
	for index := range endpoints {
		views = append(views, endpointView(&endpoints[index]))
	}

	return views, nil
}

// GetEndpoint verifies access using the borrower recorded with the endpoint.
func (q *Queries) GetEndpoint(ctx context.Context, id string) (EndpointView, error) {
	_, err := identity.PrincipalFromContext(ctx)
	if err != nil {
		return EndpointView{}, err
	}

	if q.endpoints == nil {
		return EndpointView{}, endpointInventoryUnavailable()
	}

	record, err := q.endpoints.FindEndpoint(ctx, domain.EndpointID(id))
	if err != nil {
		return EndpointView{}, hideEndpointNotFound(err)
	}

	borrowerID := record.Borrower.UserID
	if record.Borrower.OrganizationID != "" {
		borrowerID = record.Borrower.OrganizationID
	}

	borrower, err := q.authorizeBorrower(ctx, borrowerID)
	if err != nil {
		return EndpointView{}, hideEndpointNotFound(err)
	}

	if borrower != record.Borrower {
		return EndpointView{}, apperror.NotFound("endpoint.not_found")
	}

	return endpointView(&record.Endpoint), nil
}

func hideEndpointNotFound(err error) error {
	problem, ok := apperror.As(err)
	if ok && problem.Kind == apperror.KindNotFound {
		return apperror.NotFound("endpoint.not_found")
	}

	return err
}

func endpointView(endpoint *domain.Endpoint) EndpointView {
	state := endpoint.Snapshot()

	return EndpointView{
		ID:                string(state.ID),
		PublicName:        state.PublicName,
		InstanceID:        state.InstanceID,
		Port:              state.Port,
		DNS:               string(state.DNS),
		Route:             string(state.Route),
		TLS:               string(state.TLS),
		ObservedAt:        state.ObservedAt,
		ActiveOperationID: state.ActiveOperationID,
	}
}

func endpointInventoryUnavailable() error {
	return apperror.New(
		apperror.KindUnavailable,
		"api.not_implemented",
		"endpoint inventory is unavailable",
	)
}
