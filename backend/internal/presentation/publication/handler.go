// Package publication converts publication API requests and responses.
package publication

import (
	"context"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// Handler serves the publication queries exposed by the API.
type Handler struct {
	queries *app.Queries
}

// NewHandler connects the publication queries to HTTP.
func NewHandler(queries *app.Queries) *Handler {
	return &Handler{queries: queries}
}

// ListPublicNames returns the borrower's projected inventory.
func (h *Handler) ListPublicNames(
	ctx context.Context,
	request openapi.ListPublicNamesRequestObject,
) (openapi.ListPublicNamesResponseObject, error) {
	if h == nil {
		return nil, openapi.ErrNotImplemented
	}

	views, err := h.queries.ListPublicNames(ctx, request.BorrowerId)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.PublicName, 0, len(views))
	for _, view := range views {
		items = append(
			items,
			openapi.PublicName{Name: view.Name, Status: openapi.PublicNameStatus(view.Status)},
		)
	}

	return openapi.ListPublicNames200JSONResponse{Items: items}, nil
}
