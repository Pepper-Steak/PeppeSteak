package compute_test

import (
	"errors"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

func TestInstanceTransitions(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		stage, desired, observed, busy, action string
		allowed                                bool
	}{
		{"creating", "running", "unknown", "", compute.Delete, true},
		{"creating", "running", "unknown", "op", compute.Delete, false},
		{"creating", "running", "unknown", "", compute.Stop, false},
		{"awaiting_first_boot", "running", "running", "", compute.Stop, false},
		{"ready", "running", "running", "", compute.Start, false},
		{"ready", "running", "running", "", compute.Stop, true},
		{"ready", "stopped", "stopped", "", compute.Start, true},
		{"ready", "stopped", "stopped", "op", compute.Start, false},
		{"deleting", "stopped", "unknown", "", compute.Lookup, false},
		{"creating", "running", "unknown", "op", compute.Lookup, true},
		{"awaiting_first_boot", "running", "unknown", "op", compute.Lookup, true},
		{"ready", "running", "running", "", compute.Lookup, true},
	} {
		state := compute.Snapshot{
			Lifecycle:         testCase.stage,
			Desired:           testCase.desired,
			Observed:          testCase.observed,
			ActiveOperationID: testCase.busy,
			LookupEnabled:     true,
		}
		instance := compute.Restore(&state)

		err := instance.Apply(testCase.action, "new-op", false)
		if testCase.allowed != (err == nil) {
			t.Errorf("%+v: %v", testCase, err)
		}

		if err != nil && (!errors.Is(err, compute.ErrState) || instance.Snapshot() != state) {
			t.Errorf("rejected transition mutated state: %+v", testCase)
		}

		if err == nil && testCase.action == compute.Lookup {
			state.LookupEnabled = false
			if instance.Snapshot() != state {
				t.Errorf("lookup changed other VM fields: %+v", testCase)
			}
		}
	}
}

func TestDeleteAfterInterruptedCreation(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, lifecycle, creationID, status, deletionID string
		wantErr                                         error
	}{
		{"failed", compute.LifecycleCreating, "create-op", "failed", "delete-op", nil},
		{"waiting for input", compute.LifecycleCreating, "create-op", "waiting_for_input", "delete-op", nil},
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
			instance := compute.Restore(&state)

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
