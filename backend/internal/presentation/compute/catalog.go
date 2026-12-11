// Package compute adapts VM catalog, query, and mutation use cases to the public OpenAPI contract.
package compute

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// CatalogHandler serves the compute catalog endpoints.
type CatalogHandler struct{ catalog *app.Catalog }

// NewHandler connects HTTP to the catalog use cases.
func NewHandler(catalog *app.Catalog) *CatalogHandler { return &CatalogHandler{catalog: catalog} }

// ListTemplates returns the names and IDs of available Linux templates.
func (h *CatalogHandler) ListTemplates(
	ctx context.Context,
	_ openapi.ListTemplatesRequestObject,
) (openapi.ListTemplatesResponseObject, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	views, err := h.catalog.ListTemplates(ctx, caller)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.Template, 0, len(views))
	for _, view := range views {
		items = append(items, openapi.Template{Id: view.ID, Name: view.Name})
	}

	return openapi.ListTemplates200JSONResponse{Items: items}, nil
}

// ListSizes returns only size fields exposed to the API client.
func (h *CatalogHandler) ListSizes(
	ctx context.Context,
	_ openapi.ListSizesRequestObject,
) (openapi.ListSizesResponseObject, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	views, err := h.catalog.ListSizes(ctx, caller)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.Size, 0, len(views))
	for _, view := range views {
		items = append(
			items,
			openapi.Size{
				Id:         view.ID,
				Name:       view.Name,
				CpuCores:   view.CPUCores,
				MemoryMiB:  view.MemoryMiB,
				StorageGiB: view.StorageGiB,
			},
		)
	}

	return openapi.ListSizes200JSONResponse{Items: items}, nil
}
