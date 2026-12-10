package compute_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

func mustSource(t *testing.T, host string, vmid int) compute.TemplateSource {
	t.Helper()

	source, err := compute.NewTemplateSource(host, vmid)
	if err != nil {
		t.Fatal(err)
	}

	return source
}

func TestTemplateSourceBounds(t *testing.T) {
	t.Parallel()

	source, err := compute.NewTemplateSource("host", compute.MinTemplateVMID)
	if err != nil || source.HostID() != "host" || source.VMID() != 100 {
		t.Fatalf("source = %+v, err = %v", source, err)
	}

	highest, err := compute.NewTemplateSource("host", compute.MaxTemplateVMID)
	if err != nil || highest.VMID() != 999_999_999 {
		t.Fatalf("highest = %+v, err = %v", highest, err)
	}

	for _, input := range []struct {
		host string
		vmid int
	}{
		{"host", 99},
		{"host", 0},
		{"host", -1},
		{"host", compute.MaxTemplateVMID + 1},
		{" ", 100},
		{"", 100},
	} {
		_, err := compute.NewTemplateSource(input.host, input.vmid)
		if !errors.Is(err, compute.ErrInvalidTemplateSource) {
			t.Errorf("input %+v: %v", input, err)
		}
	}
}

func TestRegisterTemplate(t *testing.T) {
	t.Parallel()

	now := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	sources := []compute.TemplateSource{mustSource(t, "a", 100), mustSource(t, "b", 9000)}

	for _, name := range []string{"x", strings.Repeat("é", 64)} {
		item, err := compute.RegisterTemplate("id", name, sources, now)
		if err != nil || item.ID() != "id" || item.Name() != name || !item.Enabled() ||
			!item.CreatedAt().Equal(now) || len(item.Sources()) != 2 ||
			!item.HasHost("a") || item.HasHost("c") {
			t.Fatalf("template = %+v, err = %v", item, err)
		}

		if item.Catalog().ID() != "id" || !item.Catalog().Enabled() {
			t.Fatalf("projection = %+v", item.Catalog())
		}
	}

	for _, name := range []string{
		"", "  ", strings.Repeat("é", 65),
		"Ubuntu\x00", "Ubuntu\n", "Ubuntu\u200b", "\u202eutnubU",
	} {
		_, err := compute.RegisterTemplate("id", name, sources, now)
		if !errors.Is(err, compute.ErrInvalidTemplateName) {
			t.Errorf("name %q: %v", name, err)
		}
	}

	_, err := compute.RegisterTemplate(" ", "name", sources, now)
	if !errors.Is(err, compute.ErrInvalidTemplate) {
		t.Errorf("blank id: %v", err)
	}

	_, err = compute.RegisterTemplate("id", "name", nil, now)
	if !errors.Is(err, compute.ErrNoTemplateSources) {
		t.Errorf("empty sources: %v", err)
	}

	duplicate := []compute.TemplateSource{mustSource(t, "a", 100), mustSource(t, "a", 101)}

	_, err = compute.RegisterTemplate("id", "name", duplicate, now)
	if !errors.Is(err, compute.ErrDuplicateTemplateHost) {
		t.Errorf("duplicate host: %v", err)
	}

	_, err = compute.RegisterTemplate("id", "name", []compute.TemplateSource{{}}, now)
	if !errors.Is(err, compute.ErrInvalidTemplateSource) {
		t.Errorf("zero source: %v", err)
	}
}

func TestRegisteredTemplateChanges(t *testing.T) {
	t.Parallel()

	sources := []compute.TemplateSource{mustSource(t, "a", 100)}

	original, err := compute.RegisterTemplate("id", "old", sources, time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	renamed, err := original.Rename("new")
	if err != nil || renamed.Name() != "new" || original.Name() != "old" {
		t.Fatalf("rename: %+v, %v (original %q)", renamed, err, original.Name())
	}

	_, err = original.Rename(" ")
	if !errors.Is(err, compute.ErrInvalidTemplateName) {
		t.Fatalf("blank rename: %v", err)
	}

	_, err = original.Rename("new\u200b")
	if !errors.Is(err, compute.ErrInvalidTemplateName) {
		t.Fatalf("zero-width rename: %v", err)
	}

	disabled := renamed.Disable()
	if disabled.Enabled() || !renamed.Enabled() || disabled.Name() != "new" ||
		disabled.Catalog().Enabled() {
		t.Fatalf("disable: %+v", disabled)
	}

	reenabled := disabled.Disable().Enable()
	if !reenabled.Enabled() || len(reenabled.Sources()) != 1 {
		t.Fatalf("enable: %+v", reenabled)
	}

	restored, err := compute.RestoreRegisteredTemplate("id", "n", false, sources, time.Time{})
	if err != nil || restored.Enabled() {
		t.Fatalf("restore: %+v, %v", restored, err)
	}
}

func TestRegisteredTemplateSourcesAreCopied(t *testing.T) {
	t.Parallel()

	input := []compute.TemplateSource{mustSource(t, "a", 100)}

	item, err := compute.RegisterTemplate("id", "name", input, time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	input[0] = mustSource(t, "z", 200)
	item.Sources()[0] = mustSource(t, "y", 300)

	if got := item.Sources()[0]; got.HostID() != "a" || got.VMID() != 100 {
		t.Fatalf("aggregate was modified from outside: %+v", got)
	}
}

func TestEnsureSourcesUnregistered(t *testing.T) {
	t.Parallel()

	registered, err := compute.RegisterTemplate(
		"old", "old", []compute.TemplateSource{mustSource(t, "a", 100), mustSource(t, "b", 200)},
		time.Time{},
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]struct {
		sources []compute.TemplateSource
		taken   bool
	}{
		"same pair": {[]compute.TemplateSource{mustSource(t, "a", 100)}, true},
		"one pair of two": {
			[]compute.TemplateSource{mustSource(t, "c", 300), mustSource(t, "b", 200)},
			true,
		},
		"same host other vmid": {[]compute.TemplateSource{mustSource(t, "a", 101)}, false},
		"same vmid other host": {[]compute.TemplateSource{mustSource(t, "c", 100)}, false},
		"disjoint":             {[]compute.TemplateSource{mustSource(t, "c", 300)}, false},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			candidate, candidateErr := compute.RegisterTemplate(
				"new",
				"new",
				test.sources,
				time.Time{},
			)
			if candidateErr != nil {
				t.Fatal(candidateErr)
			}

			for _, existing := range []compute.RegisteredTemplate{registered, registered.Disable()} {
				got := compute.EnsureSourcesUnregistered(
					[]compute.RegisteredTemplate{existing},
					candidate,
				)
				if test.taken != errors.Is(got, compute.ErrTemplateSourceRegistered) {
					t.Fatalf("taken = %v, got %v", test.taken, got)
				}

				if test.taken != candidate.SharesSourceWith(existing) {
					t.Fatalf("SharesSourceWith = %v", !test.taken)
				}
			}
		})
	}

	err = compute.EnsureSourcesUnregistered(nil, registered)
	if err != nil {
		t.Fatalf("empty registry: %v", err)
	}
}
