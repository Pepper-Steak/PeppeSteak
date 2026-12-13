package compute_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

var errRegistryUnavailable = errors.New("registry unavailable")

type registry struct {
	items []domain.Template
	err   error
	calls int
}

func (r *registry) ListTemplates(context.Context) ([]domain.Template, error) {
	r.calls++

	return r.items, r.err
}

func TestCatalogRequiresPrincipal(t *testing.T) {
	t.Parallel()

	source := &registry{}

	catalog := compute.NewCatalog(source, nil)

	_, err := catalog.ListTemplates(t.Context(), appactor.Principal{})
	if err == nil || source.calls != 0 {
		t.Fatalf("templates: err = %v, reads = %d", err, source.calls)
	}

	_, err = catalog.ListSizes(t.Context(), appactor.Principal{})
	if err == nil {
		t.Fatal("sizes accepted anonymous caller")
	}
}

func TestCatalogReadsCurrentTemplates(t *testing.T) {
	t.Parallel()

	item, err := domain.NewTemplate("template", "Test Linux", true)
	if err != nil {
		t.Fatal(err)
	}

	disabled, err := domain.NewTemplate(item.ID(), item.Name(), false)
	if err != nil {
		t.Fatal(err)
	}

	source := &registry{items: []domain.Template{item}}
	catalog := compute.NewCatalog(source, nil)
	ctx := appactor.WithPrincipal(t.Context(), appactor.Principal{UserID: "user", Role: "borrower"})

	caller := appactor.Principal{UserID: "user", Role: "borrower"}

	listed, err := catalog.ListTemplates(ctx, caller)
	if err != nil ||
		!slices.Equal(listed, []compute.TemplateView{{ID: item.ID(), Name: item.Name()}}) {
		t.Fatalf("listed = %v, err = %v", listed, err)
	}

	source.items = []domain.Template{disabled}

	listed, err = catalog.ListTemplates(ctx, caller)
	if err != nil || len(listed) != 0 {
		t.Fatalf("after disable: %v, err = %v", listed, err)
	}

	source.err = errRegistryUnavailable

	_, err = catalog.ListTemplates(ctx, caller)
	if !errors.Is(err, source.err) {
		t.Fatalf("registry failure = %v", err)
	}
}

func TestFixedSizeCatalog(t *testing.T) {
	t.Parallel()

	size, err := domain.NewSize(
		&domain.SizeDefinition{
			ID:            "fixture",
			Name:          "Test size",
			CPUCores:      1,
			MemoryMiB:     512,
			StorageGiB:    4,
			NICRateMBps:   1,
			DiskReadMBps:  1,
			DiskWriteMBps: 1,
			DiskReadIOPS:  1,
			DiskWriteIOPS: 1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	configured := []domain.Size{size}
	catalog := compute.NewCatalog(nil, configured)
	configured[0] = domain.Size{}
	want := []compute.SizeView{
		{ID: "fixture", Name: "Test size", CPUCores: 1, MemoryMiB: 512, StorageGiB: 4},
	}

	for _, role := range []string{"borrower", "owner"} {
		t.Run(role, func(t *testing.T) {
			t.Parallel()

			ctx := appactor.WithPrincipal(
				t.Context(),
				appactor.Principal{UserID: "user", Role: role},
			)

			listed, err := catalog.ListSizes(ctx, appactor.Principal{UserID: "user", Role: role})
			if err != nil || !slices.Equal(listed, want) {
				t.Fatalf("role %s: sizes = %v, err = %v", role, listed, err)
			}
		})
	}
}
