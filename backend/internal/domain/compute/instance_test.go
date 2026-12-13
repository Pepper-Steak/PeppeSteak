package compute_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

func TestInstanceTransitions(t *testing.T) {
	t.Parallel()

	const newOperation = "new-op"

	for _, testCase := range []struct {
		name                                                string
		stage, desired, observed, busy, action, operationID string
		allowed                                             bool
	}{
		{"delete during creation", "creating", "running", "unknown", "", compute.Delete, newOperation, true},
		{
			"delete while another operation is active",
			"creating", "running", "unknown", "op", compute.Delete, newOperation, false,
		},
		{"start during creation", "creating", "running", "unknown", "", compute.Start, newOperation, false},
		{"stop during creation", "creating", "running", "unknown", "", compute.Stop, newOperation, false},
		{"stop before first boot", "awaiting_first_boot", "running", "running", "", compute.Stop, newOperation, false},
		{"start ready running", "ready", "running", "running", "", compute.Start, newOperation, true},
		{"stop ready stopped", "ready", "stopped", "stopped", "", compute.Stop, newOperation, true},
		{"stop ready running", "ready", "running", "running", "", compute.Stop, newOperation, true},
		{"start ready stopped", "ready", "stopped", "stopped", "", compute.Start, newOperation, true},
		{"start when observed running", "ready", "stopped", "running", "", compute.Start, newOperation, true},
		{"stop when observed stopped", "ready", "running", "stopped", "", compute.Stop, newOperation, true},
		{"start when observed unknown", "ready", "stopped", "unknown", "", compute.Start, newOperation, true},
		{"stop when observed unknown", "ready", "running", "unknown", "", compute.Stop, newOperation, true},
		{"start while busy", "ready", "stopped", "stopped", "op", compute.Start, newOperation, false},
		{"stop while busy", "ready", "running", "running", "op", compute.Stop, newOperation, false},
		{"start without operation id", "ready", "running", "running", "", compute.Start, "", false},
		{"stop without operation id", "ready", "stopped", "stopped", "", compute.Stop, "", false},
		{"lookup while deleting", "deleting", "stopped", "unknown", "", compute.Lookup, newOperation, false},
		{"lookup while creating", "creating", "running", "unknown", "op", compute.Lookup, newOperation, true},
		{"lookup before first boot", "awaiting_first_boot", "running", "unknown", "op", compute.Lookup, newOperation, true},
		{"lookup ready", "ready", "running", "running", "", compute.Lookup, newOperation, true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			state := compute.Snapshot{
				ID:                "vm-1",
				Lifecycle:         compute.Lifecycle(testCase.stage),
				Desired:           compute.PowerState(testCase.desired),
				Observed:          compute.PowerState(testCase.observed),
				ObservedAt:        time.Unix(100, 0).UTC(),
				ActiveOperationID: testCase.busy,
				LookupEnabled:     true,
			}
			instance := mustRestore(t, &state)

			var err error

			switch testCase.action {
			case compute.Start:
				err = instance.ChangePowerState(compute.PowerTargetRunning, testCase.operationID)
			case compute.Stop:
				err = instance.ChangePowerState(compute.PowerTargetStopped, testCase.operationID)
			case compute.Lookup:
				err = instance.SetKeyLookupEnabled(false)
			case compute.Delete:
				err = instance.RequestDeletion(testCase.operationID)
			default:
				t.Fatalf("unknown action %q", testCase.action)
			}

			if testCase.allowed != (err == nil) {
				t.Errorf("%+v: %v", testCase, err)
			}

			if err != nil {
				if !errors.Is(err, compute.ErrState) || instance.Snapshot() != state {
					t.Errorf(
						"rejected transition must preserve state and return ErrState: %+v",
						testCase,
					)
				}

				return
			}

			switch testCase.action {
			case compute.Start:
				state.Desired = compute.PowerRunning
				state.ActiveOperationID = testCase.operationID
			case compute.Stop:
				state.Desired = compute.PowerStopped
				state.ActiveOperationID = testCase.operationID
			case compute.Lookup:
				state.LookupEnabled = false
			case compute.Delete:
				state.Lifecycle = compute.LifecycleDeleting
				state.ActiveOperationID = testCase.operationID
			default:
				t.Fatalf("missing expected transition for %q", testCase.action)
			}

			if got := instance.Snapshot(); got != state {
				t.Errorf("%+v: snapshot = %+v, want %+v", testCase, got, state)
			}
		})
	}
}

func TestDeleteAfterInterruptedCreation(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name                           string
		lifecycle                      compute.Lifecycle
		creationID, status, deletionID string
		wantErr                        error
	}{
		{"failed", compute.LifecycleCreating, "create-op", "failed", "delete-op", nil},
		{"waiting for input", compute.LifecycleCreating, "create-op", "waiting_for_input", "delete-op", nil},
		{"first boot failed", compute.LifecycleAwaitingFirstBoot, "create-op", "failed", "delete-op", nil},
		{"first boot waiting", compute.LifecycleAwaitingFirstBoot, "create-op", "waiting_for_input", "delete-op", nil},
		{"first boot pending", compute.LifecycleAwaitingFirstBoot, "create-op", "pending", "delete-op", compute.ErrState},
		{"first boot running", compute.LifecycleAwaitingFirstBoot, "create-op", "running", "delete-op", compute.ErrState},
		{"pending", compute.LifecycleCreating, "create-op", "pending", "delete-op", compute.ErrState},
		{"running", compute.LifecycleCreating, "create-op", "running", "delete-op", compute.ErrState},
		{"succeeded", compute.LifecycleCreating, "create-op", "succeeded", "delete-op", compute.ErrState},
		{"canceled", compute.LifecycleCreating, "create-op", "canceled", "delete-op", compute.ErrState},
		{"unknown status", compute.LifecycleCreating, "create-op", "unexpected", "delete-op", compute.ErrState},
		{"empty status", compute.LifecycleCreating, "create-op", "", "delete-op", compute.ErrState},
		{"wrong creation", compute.LifecycleCreating, "other-op", "failed", "delete-op", compute.ErrState},
		{"empty creation", compute.LifecycleCreating, "", "failed", "delete-op", compute.ErrState},
		{"empty deletion", compute.LifecycleCreating, "create-op", "failed", "", compute.ErrState},
		{"same operation ID", compute.LifecycleCreating, "create-op", "failed", "create-op", compute.ErrState},
		{"ready instance", compute.LifecycleReady, "create-op", "failed", "delete-op", compute.ErrState},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			state := compute.Snapshot{
				ID: "instance-1", Lifecycle: testCase.lifecycle, ActiveOperationID: "create-op",
				HostID: "host", IPAddress: "192.0.2.2", LendingID: "loan",
				Desired: compute.PowerRunning, Observed: compute.PowerUnknown, LookupEnabled: true,
			}
			instance := mustRestore(t, &state)

			err := instance.DeleteAfterInterruptedCreation(
				testCase.creationID,
				testCase.status,
				testCase.deletionID,
			)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("error = %v, want %v", err, testCase.wantErr)
			}

			if testCase.wantErr == nil {
				state.Lifecycle = compute.LifecycleDeleting
				state.ActiveOperationID = testCase.deletionID
			}

			if got := instance.Snapshot(); got != state {
				t.Fatalf("snapshot = %+v, want %+v", got, state)
			}
		})
	}
}
