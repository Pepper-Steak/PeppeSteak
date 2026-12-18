package publication

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// AdminHandler は貸し手向けの公開サービス照会を HTTP に結ぶ。
type AdminHandler struct {
	queries *app.AdminEndpointQueries
}

// NewAdminHandler は貸出別の公開サービス一覧のユースケースを受け取る。
func NewAdminHandler(queries *app.AdminEndpointQueries) AdminHandler {
	return AdminHandler{queries: queries}
}

// AdminListLendingEndpoints は指定された貸出の公開サービスを EndpointList で返す。
func (h AdminHandler) AdminListLendingEndpoints(
	ctx context.Context,
	request openapi.AdminListLendingEndpointsRequestObject,
) (openapi.AdminListLendingEndpointsResponseObject, error) {
	caller, err := actor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	views, err := h.queries.ListByLending(ctx, caller, request.LendingId)
	if err != nil {
		return nil, err
	}

	return openapi.AdminListLendingEndpoints200JSONResponse{Items: toEndpoints(views)}, nil
}
