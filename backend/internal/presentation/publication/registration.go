// Package publication converts publication API requests and responses.
package publication

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// RegistrationHandler serves asynchronous publication registration.
type RegistrationHandler struct {
	registrations *app.Registrations
}

// NewRegistrationHandler connects the registration use case to HTTP.
func NewRegistrationHandler(registrations *app.Registrations) *RegistrationHandler {
	return &RegistrationHandler{registrations: registrations}
}

// CreateEndpoint returns the accepted Operation and its polling location.
func (h *RegistrationHandler) CreateEndpoint(
	ctx context.Context,
	request openapi.CreateEndpointRequestObject,
) (openapi.CreateEndpointResponseObject, error) {
	if h == nil || h.registrations == nil {
		return nil, openapi.ErrNotImplemented
	}

	if request.Body == nil {
		return nil, apperror.Invalid("body", "request.body_required", "request body is required")
	}

	view, err := h.registrations.Create(
		ctx,
		request.Params.IdempotencyKey,
		app.CreateEndpointCommand{
			BorrowerID: request.BorrowerId,
			PublicName: request.Body.PublicName,
			InstanceID: request.Body.InstanceId,
			Port:       request.Body.Port,
		},
	)
	if err != nil {
		return nil, err
	}

	return openapi.CreateEndpoint202JSONResponse{
		AcceptedJSONResponse: lending.AcceptedOperation(&view),
	}, nil
}

// DeleteEndpoint returns the accepted removal operation and its polling location.
func (h *RegistrationHandler) DeleteEndpoint(
	ctx context.Context,
	request openapi.DeleteEndpointRequestObject,
) (openapi.DeleteEndpointResponseObject, error) {
	if h == nil || h.registrations == nil {
		return nil, openapi.ErrNotImplemented
	}

	view, err := h.registrations.Delete(ctx, request.Params.IdempotencyKey, request.EndpointId)
	if err != nil {
		return nil, err
	}

	return openapi.DeleteEndpoint202JSONResponse{
		AcceptedJSONResponse: lending.AcceptedOperation(&view),
	}, nil
}

// FindOperation returns the public operation view, or found=false outside publication.
func (h *RegistrationHandler) FindOperation(
	ctx context.Context,
	id string,
) (openapi.Operation, bool, error) {
	if h == nil {
		var empty openapi.Operation

		return empty, false, nil
	}

	view, found, err := h.registrations.FindOperation(ctx, id)
	if err != nil || !found {
		return openapi.Operation{}, found, err
	}

	return lending.OperationDTO(&view), true, nil
}
