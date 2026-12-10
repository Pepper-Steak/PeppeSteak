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

	for _, input := range []struct {
		host string
		vmid int
	}{{"host", 99}, {"host", 0}, {"host", -1}, {" ", 100}, {"", 100}} {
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

	for _, name := range []string{"", "  ", strings.Repeat("é", 65)} {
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
