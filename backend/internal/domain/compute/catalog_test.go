package compute_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

func TestTemplateDefinition(t *testing.T) {
	t.Parallel()

	name := strings.Repeat("é", 64)

	tests := []struct {
		name    string
		enabled bool
	}{
		{name: "disabled", enabled: false},
		{name: "enabled", enabled: true},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			item, err := compute.NewTemplate("fixture", name, testCase.enabled)
			if err != nil || item.ID() != "fixture" || item.Name() != name ||
				item.Enabled() != testCase.enabled {
				t.Fatalf("template = %+v, err = %v", item, err)
			}
		})
	}

	invalidInputs := []struct {
		name      string
		id        string
		nameInput string
	}{
		{name: "blank id", id: " ", nameInput: "Linux"},
		{name: "blank name", id: "template", nameInput: " "},
		{name: "name exceeds limit", id: "template", nameInput: name + "é"},
	}
	for _, testCase := range invalidInputs {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := compute.NewTemplate(testCase.id, testCase.nameInput, true)
			if !errors.Is(err, compute.ErrInvalidTemplate) {
				t.Errorf("input (%q, %q): %v", testCase.id, testCase.nameInput, err)
			}
		})
	}
}

func TestSizeDefinition(t *testing.T) {
	t.Parallel()

	valid := compute.SizeDefinition{
		ID:            "fixture",
		Name:          "Test size",
		CPUCores:      1,
		MemoryMiB:     512,
		StorageGiB:    4,
		NICRateMBps:   1.5,
		DiskReadMBps:  3,
		DiskWriteMBps: 2,
		DiskReadIOPS:  20,
		DiskWriteIOPS: 10,
		Burst: compute.DiskBurstLimits{
			ReadMBps:  5,
			WriteMBps: 3,
			ReadIOPS:  25,
			WriteIOPS: 12,
		},
	}

	_, err := compute.NewSize(nil)
	if !errors.Is(err, compute.ErrInvalidSize) {
		t.Fatalf("missing definition: %v", err)
	}

	size, err := compute.NewSize(&valid)
	if err != nil || size.Definition() != valid {
		t.Fatalf("size = %+v, err = %v", size, err)
	}

	for name, invalidate := range map[string]func(*compute.SizeDefinition){
		"id":               func(d *compute.SizeDefinition) { d.ID = "" },
		"name":             func(d *compute.SizeDefinition) { d.Name = " " },
		"cores":            func(d *compute.SizeDefinition) { d.CPUCores = 0 },
		"memory":           func(d *compute.SizeDefinition) { d.MemoryMiB = -1 },
		"storage":          func(d *compute.SizeDefinition) { d.StorageGiB = 0 },
		"nic":              func(d *compute.SizeDefinition) { d.NICRateMBps = math.Inf(1) },
		"read rate":        func(d *compute.SizeDefinition) { d.DiskReadMBps = math.NaN() },
		"write rate":       func(d *compute.SizeDefinition) { d.DiskWriteMBps = 0 },
		"read IOPS":        func(d *compute.SizeDefinition) { d.DiskReadIOPS = -1 },
		"write IOPS":       func(d *compute.SizeDefinition) { d.DiskWriteIOPS = 0 },
		"read burst":       func(d *compute.SizeDefinition) { d.Burst.ReadMBps = math.Inf(1) },
		"write burst":      func(d *compute.SizeDefinition) { d.Burst.WriteMBps = 1 },
		"read burst IOPS":  func(d *compute.SizeDefinition) { d.Burst.ReadIOPS = 1 },
		"write burst IOPS": func(d *compute.SizeDefinition) { d.Burst.WriteIOPS = -1 },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			def := valid
			invalidate(&def)

			_, err := compute.NewSize(&def)
			if !errors.Is(err, compute.ErrInvalidSize) {
				t.Errorf("got %v", err)
			}
		})
	}
}
