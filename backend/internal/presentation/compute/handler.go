package compute

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/payload"
	presprocessmanager "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
)

// Handler converts VM requests and responses at the HTTP boundary.
type Handler struct{ Service *app.Service }

// CreateInstance handles the corresponding OpenAPI operation.
func (h Handler) CreateInstance(
	ctx context.Context,
	r openapi.CreateInstanceRequestObject,
) (openapi.CreateInstanceResponseObject, error) {
	if r.Body == nil {
		return nil, payload.BodyRequired()
	}

	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	operation, err := h.Service.CreateInstance(
		ctx,
		caller,
		app.CreateInstanceCommand{
			BorrowerID:       r.BorrowerId,
			IdempotencyKey:   r.Params.IdempotencyKey,
			Name:             r.Body.Name,
			TemplateID:       r.Body.TemplateId,
			SizeID:           r.Body.SizeId,
			KeyLookupEnabled: r.Body.KeyLookupEnabled == nil || *r.Body.KeyLookupEnabled,
		},
	)
	if err != nil {
		return nil, err
	}

	return openapi.CreateInstance202JSONResponse{
		AcceptedJSONResponse: presprocessmanager.AcceptedOperation(&operation),
	}, nil
}

// StartInstance handles the corresponding OpenAPI operation.
func (h Handler) StartInstance(
	ctx context.Context,
	r openapi.StartInstanceRequestObject,
) (openapi.StartInstanceResponseObject, error) {
	accepted, err := h.changePowerState(
		ctx, r.InstanceId, r.Params.IdempotencyKey, app.PowerStateRunning,
	)
	if err != nil {
		return nil, err
	}

	return openapi.StartInstance202JSONResponse{
		AcceptedJSONResponse: accepted,
	}, nil
}

// StopInstance handles the corresponding OpenAPI operation.
func (h Handler) StopInstance(
	ctx context.Context,
	r openapi.StopInstanceRequestObject,
) (openapi.StopInstanceResponseObject, error) {
	accepted, err := h.changePowerState(
		ctx, r.InstanceId, r.Params.IdempotencyKey, app.PowerStateStopped,
	)
	if err != nil {
		return nil, err
	}

	return openapi.StopInstance202JSONResponse{
		AcceptedJSONResponse: accepted,
	}, nil
}

// DeleteInstance handles the corresponding OpenAPI operation.
func (h Handler) DeleteInstance(
	ctx context.Context,
	r openapi.DeleteInstanceRequestObject,
) (openapi.DeleteInstanceResponseObject, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	operation, err := h.Service.DeleteInstance(ctx, caller, app.DeleteInstanceCommand{
		InstanceID: r.InstanceId, IdempotencyKey: r.Params.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}

	return openapi.DeleteInstance202JSONResponse{
		AcceptedJSONResponse: presprocessmanager.AcceptedOperation(&operation),
	}, nil
}

// UpdateInstance handles the corresponding OpenAPI operation.
func (h Handler) UpdateInstance(
	ctx context.Context,
	r openapi.UpdateInstanceRequestObject,
) (openapi.UpdateInstanceResponseObject, error) {
	if r.Body == nil {
		return nil, payload.BodyRequired()
	}

	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	view, err := h.Service.SetKeyLookup(
		ctx,
		caller,
		app.SetKeyLookupCommand{
			InstanceID: r.InstanceId,
			Enabled:    r.Body.KeyLookupEnabled,
		},
	)
	if err != nil {
		return nil, err
	}

	return openapi.UpdateInstance200JSONResponse(instanceDTO(&view)), nil
}

func (h Handler) changePowerState(
	ctx context.Context,
	id, key string,
	state app.PowerState,
) (openapi.AcceptedJSONResponse, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return openapi.AcceptedJSONResponse{}, err
	}

	operation, err := h.Service.ChangePowerState(ctx, caller, app.ChangePowerStateCommand{
		InstanceID: id, IdempotencyKey: key, State: state,
	})
	if err != nil {
		return openapi.AcceptedJSONResponse{}, err
	}

	return presprocessmanager.AcceptedOperation(&operation), nil
}
