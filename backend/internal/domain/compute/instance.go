package compute

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// VM mutation kinds used by the application and worker.
const (
	Create = "create_instance"
	Start  = "start_instance"
	Stop   = "stop_instance"
	Delete = "delete_instance"
	Lookup = "update_key_lookup"
)

// Lifecycle and power values used in persisted VM snapshots.
const (
	LifecycleCreating          = "creating"
	LifecycleAwaitingFirstBoot = "awaiting_first_boot"
	LifecycleReady             = "ready"
	LifecycleDeleting          = "deleting"
	PowerRunning               = "running"
	PowerStopped               = "stopped"
	PowerUnknown               = "unknown"
)

// Errors classify invalid definitions and conflicting VM states.
var (
	ErrInvalid = errors.New("invalid instance definition")
	ErrState   = errors.New("instance state conflicts with request")
)

// Snapshot is the immutable-by-copy representation used for persistence and responses.
type Snapshot struct {
	ID, Name, BorrowerID, BorrowerKind, LendingID, TemplateID, SizeID string
	HostID, IPAddress, ActiveOperationID                              string
	Lifecycle, Desired, Observed                                      string
	LookupEnabled                                                     bool
	CreatedAt, ObservedAt                                             time.Time
}

// Instance guards lifecycle and power transitions.
type Instance struct{ state Snapshot }

// CreateVM begins provisioning. Only the worker can report observed power.
func CreateVM(initial *Snapshot) (Instance, error) {
	state := *initial
	if strings.TrimSpace(state.Name) == "" || utf8.RuneCountInString(state.Name) > 63 ||
		state.TemplateID == "" ||
		state.SizeID == "" {
		return Instance{}, ErrInvalid
	}

	state.Lifecycle = LifecycleCreating
	state.Desired = PowerRunning
	state.Observed = PowerUnknown

	return Instance{state: state}, nil
}

// Restore reconstructs the state recorded by the adapter.
func Restore(state *Snapshot) Instance { return Instance{state: *state} }

// Snapshot returns a copy suitable for persistence.
func (i *Instance) Snapshot() Snapshot { return i.state }

// Apply accepts a request without anticipating completion of the external operation.
func (i *Instance) Apply(action, operationID string, lookup bool) error {
	state := &i.state
	if state.Lifecycle != LifecycleCreating && state.Lifecycle != LifecycleAwaitingFirstBoot &&
		state.Lifecycle != LifecycleReady {
		return ErrState
	}

	if action == Lookup {
		state.LookupEnabled = lookup

		return nil
	}

	if state.ActiveOperationID != "" || operationID == "" {
		return ErrState
	}

	switch action {
	case Start, Stop:
		if state.Lifecycle != LifecycleReady {
			return ErrState
		}

		target := PowerRunning
		if action == Stop {
			target = PowerStopped
		}

		if state.Desired == target && state.Observed == target {
			return ErrState
		}

		state.Desired = target
	case Delete:
		state.Lifecycle = LifecycleDeleting
	default:
		return ErrInvalid
	}

	state.ActiveOperationID = operationID

	return nil
}

// DeleteAfterInterruptedCreation replaces an active creation that failed or is waiting for input.
func (i *Instance) DeleteAfterInterruptedCreation(
	creationID, creationStatus, deletionID string,
) error {
	state := &i.state
	if state.Lifecycle != LifecycleCreating || creationID == "" ||
		state.ActiveOperationID != creationID || deletionID == "" || creationID == deletionID {
		return ErrState
	}

	if creationStatus != "failed" && creationStatus != "waiting_for_input" {
		return ErrState
	}

	state.Lifecycle = LifecycleDeleting
	state.ActiveOperationID = deletionID

	return nil
}
