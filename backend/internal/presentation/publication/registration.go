package publication

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/payload"
	presprocessmanager "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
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
	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	view, err := h.registrations.Create(
		ctx,
		caller,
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
		AcceptedJSONResponse: presprocessmanager.AcceptedOperation(&view),
	}, nil
}

// DeleteEndpoint returns the accepted removal operation and its polling location.
func (h *RegistrationHandler) DeleteEndpoint(
	ctx context.Context,
	request openapi.DeleteEndpointRequestObject,
) (openapi.DeleteEndpointResponseObject, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	view, err := h.registrations.Delete(
		ctx,
		caller,
		request.Params.IdempotencyKey,
		request.EndpointId,
	)
	if err != nil {
		return nil, err
	}

	return openapi.DeleteEndpoint202JSONResponse{
		AcceptedJSONResponse: presprocessmanager.AcceptedOperation(&view),
	}, nil
}
