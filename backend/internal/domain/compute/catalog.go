// Package compute models VM templates, sizes, lifecycles, power and connection states.
package compute

import (
	"errors"
	"math"
	"strings"
	"unicode/utf8"
)

const maxTemplateNameRunes = 64

// Catalog definition errors indicate invalid configuration or stored data.
var (
	ErrInvalidTemplate = errors.New("compute: invalid template")
	ErrInvalidSize     = errors.New("compute: invalid VM size")
)

// Template is the catalog projection of a Linux template registered by the lender.
type Template struct {
	id      string
	name    string
	enabled bool
}

// NewTemplate restores the current display name and enabled state from the registry.
func NewTemplate(id, name string, enabled bool) (Template, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(name) == "" ||
		utf8.RuneCountInString(name) > maxTemplateNameRunes {
		return Template{}, ErrInvalidTemplate
	}

	return Template{id: id, name: name, enabled: enabled}, nil
}

// ID returns the template's stable identifier.
func (t Template) ID() string { return t.id }

// Name returns its display name.
func (t Template) Name() string { return t.name }

// Enabled reports whether the template is offered for new VMs.
func (t Template) Enabled() bool { return t.enabled }

// SizeDefinition contains public capacity and internal creation limits (D-66).
// Bandwidth fields are MB/s. IOPS fields are operations per second.
type SizeDefinition struct {
	ID            string
	Name          string
	CPUCores      int
	MemoryMiB     int
	StorageGiB    int
	NICRateMBps   float64
	DiskReadMBps  float64
	DiskWriteMBps float64
	DiskReadIOPS  int
	DiskWriteIOPS int
	Burst         DiskBurstLimits
}

// DiskBurstLimits holds D-66's optional short-term disk maxima. Zero leaves a maximum unset.
type DiskBurstLimits struct {
	ReadMBps  float64
	WriteMBps float64
	ReadIOPS  int
	WriteIOPS int
}

// Size stores an immutable, validated definition.
type Size struct{ definition SizeDefinition }

// NewSize requires a complete definition before a size can be offered.
func NewSize(def *SizeDefinition) (Size, error) {
	if def == nil {
		return Size{}, ErrInvalidSize
	}

	hasIdentity := strings.TrimSpace(def.ID) != "" && strings.TrimSpace(def.Name) != ""
	hasCapacity := def.CPUCores > 0 && def.MemoryMiB > 0 && def.StorageGiB > 0
	hasBandwidth := positiveRate(def.NICRateMBps) && positiveRate(def.DiskReadMBps) &&
		positiveRate(def.DiskWriteMBps)
	hasIOPS := def.DiskReadIOPS > 0 && def.DiskWriteIOPS > 0

	if !hasIdentity || !hasCapacity || !hasBandwidth || !hasIOPS || !def.validBurstLimits() {
		return Size{}, ErrInvalidSize
	}

	return Size{definition: *def}, nil
}

// Definition returns a copy, including limits needed by VM creation.
func (s *Size) Definition() SizeDefinition { return s.definition }

func positiveRate(rate float64) bool { return rate > 0 && !math.IsInf(rate, 1) }

func (def *SizeDefinition) validBurstLimits() bool {
	burst := def.Burst

	return validBurstRate(burst.ReadMBps, def.DiskReadMBps) &&
		validBurstRate(burst.WriteMBps, def.DiskWriteMBps) &&
		(burst.ReadIOPS == 0 || burst.ReadIOPS >= def.DiskReadIOPS) &&
		(burst.WriteIOPS == 0 || burst.WriteIOPS >= def.DiskWriteIOPS)
}

func validBurstRate(maximum, sustained float64) bool {
	return maximum == 0 || (maximum >= sustained && positiveRate(maximum))
}
