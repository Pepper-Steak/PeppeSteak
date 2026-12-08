package compute

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// Handler converts VM requests and responses at the HTTP boundary.
type Handler struct{ Service *app.Service }

// CreateInstance handles the corresponding OpenAPI operation.
func (h Handler) CreateInstance(
	ctx context.Context,
	r openapi.CreateInstanceRequestObject,
) (openapi.CreateInstanceResponseObject, error) {
	if r.Body == nil {
		return nil, apperror.Invalid("body", "request.required_field", "body is required")
	}

	result, err := h.Service.Execute(
		ctx,
		app.Command{
			Action:        app.Create,
			Target:        r.BorrowerId,
			Key:           r.Params.IdempotencyKey,
			Name:          r.Body.Name,
			TemplateID:    r.Body.TemplateId,
			SizeID:        r.Body.SizeId,
			LookupEnabled: r.Body.KeyLookupEnabled == nil || *r.Body.KeyLookupEnabled,
		},
	)
	if err != nil {
		return nil, err
	}

	return openapi.CreateInstance202JSONResponse{
		AcceptedJSONResponse: lending.AcceptedOperation(&result.Operation),
	}, nil
}

// StartInstance handles the corresponding OpenAPI operation.
func (h Handler) StartInstance(
	ctx context.Context,
	r openapi.StartInstanceRequestObject,
) (openapi.StartInstanceResponseObject, error) {
	accepted, err := h.change(ctx, r.InstanceId, r.Params.IdempotencyKey, app.Start)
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
	accepted, err := h.change(ctx, r.InstanceId, r.Params.IdempotencyKey, app.Stop)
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
	accepted, err := h.change(ctx, r.InstanceId, r.Params.IdempotencyKey, app.Delete)
	if err != nil {
		return nil, err
	}

	return openapi.DeleteInstance202JSONResponse{
		AcceptedJSONResponse: accepted,
	}, nil
}

// UpdateInstance handles the corresponding OpenAPI operation.
func (h Handler) UpdateInstance(
	ctx context.Context,
	r openapi.UpdateInstanceRequestObject,
) (openapi.UpdateInstanceResponseObject, error) {
	if r.Body == nil {
		return nil, apperror.Invalid("body", "request.required_field", "body is required")
	}

	result, err := h.Service.Execute(
		ctx,
		app.Command{
			Action: app.Lookup, Key: "", Name: "", TemplateID: "", SizeID: "",
			Target:        r.InstanceId,
			LookupEnabled: r.Body.KeyLookupEnabled,
		},
	)
	if err != nil {
		return nil, err
	}

	state := result.Instance

	view := openapi.Instance{
		IpAddress: nil, ActiveOperationId: nil, ObservedAt: nil,
		Id:   state.ID,
		Name: state.Name,
		Borrower: openapi.BorrowerRef{
			Kind: openapi.BorrowerKind(state.BorrowerKind),
			Id:   state.BorrowerID,
		},
		LendingId:        state.LendingID,
		SizeId:           state.SizeID,
		TemplateId:       state.TemplateID,
		CreatedAt:        state.CreatedAt,
		DesiredState:     openapi.DesiredPowerState(state.Desired),
		ObservedState:    openapi.ObservedPowerState(state.Observed),
		Lifecycle:        openapi.InstanceLifecycle(state.Lifecycle),
		KeyLookupEnabled: state.LookupEnabled,
	}
	if state.IPAddress != "" {
		view.IpAddress = &state.IPAddress
	}

	if state.ActiveOperationID != "" {
		view.ActiveOperationId = &state.ActiveOperationID
	}

	if !state.ObservedAt.IsZero() {
		view.ObservedAt = &state.ObservedAt
	}

	return openapi.UpdateInstance200JSONResponse(view), nil
}

func (h Handler) change(
	ctx context.Context,
	id, key, action string,
) (openapi.AcceptedJSONResponse, error) {
	command := app.Command{
		Action:        action,
		Target:        id,
		Key:           key,
		Name:          "",
		SizeID:        "",
		TemplateID:    "",
		LookupEnabled: false,
	}

	result, err := h.Service.Execute(ctx, command)
	if err != nil {
		return openapi.AcceptedJSONResponse{}, err
	}

	return lending.AcceptedOperation(&result.Operation), nil
}
