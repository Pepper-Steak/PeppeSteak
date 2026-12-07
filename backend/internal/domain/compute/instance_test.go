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

	state := compute.Snapshot{
		Lifecycle: compute.LifecycleCreating, ActiveOperationID: "create-op",
		HostID: "host", IPAddress: "192.0.2.2",
	}
	instance := compute.Restore(&state)

	err := instance.DeleteAfterInterruptedCreation("other-op", "delete-op")
	if !errors.Is(err, compute.ErrState) || instance.Snapshot() != state {
		t.Fatal("must retain a different active operation")
	}

	err = instance.DeleteAfterInterruptedCreation("create-op", "delete-op")
	state.Lifecycle = compute.LifecycleDeleting
	state.ActiveOperationID = "delete-op"

	if err != nil || instance.Snapshot() != state {
		t.Fatalf("deletion changed more than the lifecycle and operation: %v", err)
	}
}
