// Package compute provides VM catalog, query, and mutation use cases.
package compute

import (
	"context"
	"slices"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

// TemplateReader reads the current registry shared with template management (#51).
type TemplateReader interface {
	ListTemplates(ctx context.Context) ([]domain.Template, error)
}

// Catalog keeps the fixed sizes and reads registered templates on each request.
type Catalog struct {
	templates TemplateReader
	sizes     []domain.Size
}

// NewCatalog takes a snapshot of configured sizes. A nil reader denotes an unconfigured registry.
func NewCatalog(templates TemplateReader, sizes []domain.Size) *Catalog {
	return &Catalog{templates: templates, sizes: slices.Clone(sizes)}
}

// TemplateView contains the public fields of an enabled template.
type TemplateView struct {
	ID   string
	Name string
}

// SizeView contains the capacity fields offered by the public catalog.
type SizeView struct {
	ID         string
	Name       string
	CPUCores   int
	MemoryMiB  int
	StorageGiB int
}

// ListTemplates allows every authenticated user to inspect enabled templates.
func (c *Catalog) ListTemplates(
	ctx context.Context,
	caller appactor.Principal,
) ([]TemplateView, error) {
	if caller.UserID == "" {
		return nil, apperror.Unauthenticated()
	}

	views := make([]TemplateView, 0)

	if c.templates == nil {
		return views, nil
	}

	templates, err := c.templates.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}

	for _, item := range templates {
		if item.Enabled() {
			views = append(views, TemplateView{ID: item.ID(), Name: item.Name()})
		}
	}

	return views, nil
}

// ListSizes lists the fixed sizes to any authenticated user.
func (c *Catalog) ListSizes(_ context.Context, caller appactor.Principal) ([]SizeView, error) {
	if caller.UserID == "" {
		return nil, apperror.Unauthenticated()
	}

	views := make([]SizeView, 0, len(c.sizes))
	for index := range c.sizes {
		def := c.sizes[index].Definition()
		views = append(
			views,
			SizeView{
				ID:         def.ID,
				Name:       def.Name,
				CPUCores:   def.CPUCores,
				MemoryMiB:  def.MemoryMiB,
				StorageGiB: def.StorageGiB,
			},
		)
	}

	return views, nil
}
