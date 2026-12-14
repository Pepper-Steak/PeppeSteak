package compute

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	presprocessmanager "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
)

// AdminHandler は貸し手向けの VM の一覧と削除を HTTP に結ぶ。
type AdminHandler struct {
	queries  *app.AdminInstanceQueries
	deletion *app.AdminDeletion
}

// NewAdminHandler は一覧と削除のユースケースを受け取る。
func NewAdminHandler(queries *app.AdminInstanceQueries, deletion *app.AdminDeletion) AdminHandler {
	return AdminHandler{queries: queries, deletion: deletion}
}

// AdminListLendingInstances は貸出の VM を、終了した貸出に残ったものも含めて返す。
func (h AdminHandler) AdminListLendingInstances(
	ctx context.Context,
	request openapi.AdminListLendingInstancesRequestObject,
) (openapi.AdminListLendingInstancesResponseObject, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	views, err := h.queries.ListByLending(ctx, caller, request.LendingId)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.Instance, 0, len(views))
	for index := range views {
		items = append(items, instanceDTO(&views[index]))
	}

	return openapi.AdminListLendingInstances200JSONResponse{Items: items}, nil
}

// AdminDeleteInstance は終了した貸出に残った VM の削除を受け付ける。
func (h AdminHandler) AdminDeleteInstance(
	ctx context.Context,
	request openapi.AdminDeleteInstanceRequestObject,
) (openapi.AdminDeleteInstanceResponseObject, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	view, err := h.deletion.Delete(ctx, caller, request.InstanceId, request.Params.IdempotencyKey)
	if err != nil {
		return nil, err
	}

	return openapi.AdminDeleteInstance202JSONResponse{
		AcceptedJSONResponse: presprocessmanager.AcceptedOperation(&view),
	}, nil
}
