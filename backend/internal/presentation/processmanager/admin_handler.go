package processmanager

import (
	"context"
	"errors"
	"net/http"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// AdminHandler は貸し手向けの Operation 一覧を HTTP に結ぶ。
type AdminHandler struct {
	queries *app.AdminQueries
}

// NewAdminHandler は一覧のユースケースを受け取る。
func NewAdminHandler(queries *app.AdminQueries) AdminHandler {
	return AdminHandler{queries: queries}
}

// AdminListOperations は借り手と Worker のすべての Operation を貸し手に返す。
func (h AdminHandler) AdminListOperations(
	ctx context.Context,
	request openapi.AdminListOperationsRequestObject,
) (openapi.AdminListOperationsResponseObject, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	filter := app.OperationFilter{LendingID: "", Status: "", Kind: ""}
	if request.Params.LendingId != nil {
		filter.LendingID = *request.Params.LendingId
	}

	if request.Params.Status != nil {
		filter.Status = string(*request.Params.Status)
	}

	if request.Params.Kind != nil {
		filter.Kind = string(*request.Params.Kind)
	}

	views, err := h.queries.List(ctx, caller, filter)
	if errors.Is(err, app.ErrInvalidFilter) {
		return invalidFilterResponse(), nil
	}

	if err != nil {
		return nil, err
	}

	items := make([]openapi.Operation, 0, len(views))
	for index := range views {
		items = append(items, OperationDTO(&views[index]))
	}

	return openapi.AdminListOperations200JSONResponse{Items: items}, nil
}

func invalidFilterResponse() openapi.AdminListOperationsResponseObject {
	detail := "status or kind is not a known value"

	return openapi.AdminListOperations400ApplicationProblemPlusJSONResponse{
		BadRequestApplicationProblemPlusJSONResponse: openapi.BadRequestApplicationProblemPlusJSONResponse{
			Type:   "about:blank",
			Title:  http.StatusText(http.StatusBadRequest),
			Status: http.StatusBadRequest,
			Code:   "request.malformed",
			Detail: &detail,
			Errors: nil,
		},
	}
}
