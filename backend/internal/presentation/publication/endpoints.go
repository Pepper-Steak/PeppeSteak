package publication

import (
	"context"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// ListEndpoints returns the borrower's published services.
func (h *Handler) ListEndpoints(
	ctx context.Context,
	request openapi.ListEndpointsRequestObject,
) (openapi.ListEndpointsResponseObject, error) {
	if h == nil {
		return nil, openapi.ErrNotImplemented
	}

	views, err := h.queries.ListEndpoints(ctx, request.BorrowerId)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.Endpoint, 0, len(views))
	for index := range views {
		items = append(items, toEndpoint(&views[index]))
	}

	return openapi.ListEndpoints200JSONResponse{Items: items}, nil
}

// GetEndpoint returns the recorded state of one published service.
func (h *Handler) GetEndpoint(
	ctx context.Context,
	request openapi.GetEndpointRequestObject,
) (openapi.GetEndpointResponseObject, error) {
	if h == nil {
		return nil, openapi.ErrNotImplemented
	}

	view, err := h.queries.GetEndpoint(ctx, request.EndpointId)
	if err != nil {
		return nil, err
	}

	return openapi.GetEndpoint200JSONResponse(toEndpoint(&view)), nil
}

func toEndpoint(view *app.EndpointView) openapi.Endpoint {
	dto := openapi.Endpoint{
		Id:                view.ID,
		PublicName:        view.PublicName,
		InstanceId:        view.InstanceID,
		Port:              view.Port,
		Dns:               openapi.EndpointPartState(view.DNS),
		Route:             openapi.EndpointPartState(view.Route),
		Tls:               openapi.EndpointPartState(view.TLS),
		ObservedAt:        nil,
		ActiveOperationId: nil,
	}

	if !view.ObservedAt.IsZero() {
		dto.ObservedAt = &view.ObservedAt
	}

	if view.ActiveOperationID != "" {
		dto.ActiveOperationId = &view.ActiveOperationID
	}

	return dto
}
