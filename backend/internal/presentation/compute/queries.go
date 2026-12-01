package compute

import (
	"context"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// QueryHandler serves read-only VM endpoints.
type QueryHandler struct {
	queries *app.InstanceQueries
}

// NewQueryHandler connects HTTP to the VM query service.
func NewQueryHandler(queries *app.InstanceQueries) QueryHandler {
	return QueryHandler{queries: queries}
}

// ListInstances returns the selected borrower's VMs.
func (h QueryHandler) ListInstances(
	ctx context.Context,
	request openapi.ListInstancesRequestObject,
) (openapi.ListInstancesResponseObject, error) {
	if h.queries == nil {
		return nil, openapi.ErrNotImplemented
	}

	views, err := h.queries.List(ctx, request.BorrowerId)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.Instance, 0, len(views))
	for index := range views {
		items = append(items, instanceDTO(&views[index]))
	}

	return openapi.ListInstances200JSONResponse{Items: items}, nil
}

// GetInstance returns one VM in its recorded state.
func (h QueryHandler) GetInstance(
	ctx context.Context,
	request openapi.GetInstanceRequestObject,
) (openapi.GetInstanceResponseObject, error) {
	if h.queries == nil {
		return nil, openapi.ErrNotImplemented
	}

	view, err := h.queries.Get(ctx, request.InstanceId)
	if err != nil {
		return nil, err
	}

	return openapi.GetInstance200JSONResponse(instanceDTO(&view)), nil
}

// GetInstanceConnection returns the known SSH connection information.
func (h QueryHandler) GetInstanceConnection(
	ctx context.Context,
	request openapi.GetInstanceConnectionRequestObject,
) (openapi.GetInstanceConnectionResponseObject, error) {
	if h.queries == nil {
		return nil, openapi.ErrNotImplemented
	}

	view, err := h.queries.Connection(ctx, request.InstanceId)
	if err != nil {
		return nil, err
	}

	return openapi.GetInstanceConnection200JSONResponse{
		BastionHost:                view.BastionHost,
		BastionPort:                view.BastionPort,
		BastionUser:                view.BastionUser,
		BastionHostKeyFingerprint:  view.BastionFingerprint,
		InstanceAddress:            view.InstanceAddress,
		InstanceUser:               view.InstanceUser,
		InstanceHostKeyFingerprint: optionalString(&view.InstanceFingerprint),
		Status:                     openapi.ConnectionStatus(view.Status),
	}, nil
}

func instanceDTO(view *app.InstanceView) openapi.Instance {
	dto := openapi.Instance{
		Id:                view.ID,
		Name:              view.Name,
		Borrower:          borrowerDTO(view.Borrower),
		LendingId:         view.LendingID,
		TemplateId:        view.TemplateID,
		SizeId:            view.SizeID,
		Lifecycle:         openapi.InstanceLifecycle(view.Lifecycle),
		DesiredState:      openapi.DesiredPowerState(view.DesiredState),
		ObservedState:     openapi.ObservedPowerState(view.ObservedState),
		ObservedAt:        nil,
		CreatedAt:         view.CreatedAt,
		IpAddress:         optionalString(&view.IPAddress),
		KeyLookupEnabled:  view.KeyLookupEnabled,
		ActiveOperationId: optionalString(&view.ActiveOperationID),
	}
	if !view.ObservedAt.IsZero() {
		dto.ObservedAt = &view.ObservedAt
	}

	return dto
}

func borrowerDTO(borrower identity.BorrowerReference) openapi.BorrowerRef {
	if borrower.OrganizationID != "" {
		return openapi.BorrowerRef{
			Id:   borrower.OrganizationID,
			Kind: openapi.BorrowerKindOrganization,
		}
	}

	return openapi.BorrowerRef{Id: borrower.UserID, Kind: openapi.BorrowerKindUser}
}

func optionalString(value *string) *string {
	if *value == "" {
		return nil
	}

	return value
}
