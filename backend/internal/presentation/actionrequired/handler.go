// Package actionrequired serves the lender's action list over HTTP.
package actionrequired

import (
	"context"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actionrequired"
	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/payload"
)

// Handler converts the action list into the existing OpenAPI response.
type Handler struct {
	service *app.Service
}

// NewHandler wires the action list query.
func NewHandler(service *app.Service) Handler {
	return Handler{service: service}
}

// List returns the action list as a JSON array within the response object.
func (h Handler) List(ctx context.Context) (openapi.AdminListActionRequiredResponseObject, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	views, err := h.service.List(ctx, caller)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.ActionRequiredItem, 0, len(views))
	for index := range views {
		view := &views[index]
		items = append(items, openapi.ActionRequiredItem{
			Id:         view.ID,
			Reason:     openapi.ActionRequiredItemReason(view.Reason),
			Summary:    view.Summary,
			Details:    payload.OptionalString(view.Details),
			DetectedAt: view.DetectedAt,
			Target: openapi.ActionRequiredTarget{
				Type: openapi.ActionRequiredTargetType(view.TargetKind),
				Id:   payload.OptionalString(view.TargetID),
				Name: payload.OptionalString(view.TargetName),
			},
		})
	}

	return openapi.AdminListActionRequired200JSONResponse{Items: items}, nil
}
