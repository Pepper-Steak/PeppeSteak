package compute_test

import (
	"errors"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

func TestCheckAdminDeletion(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, lending, lifecycle string
		want                     error
	}{
		{"terminated ready", "terminated", compute.LifecycleReady, nil},
		{"terminated creating", "terminated", compute.LifecycleCreating, nil},
		{"terminated first boot", "terminated", compute.LifecycleAwaitingFirstBoot, nil},
		{"active", "active", compute.LifecycleReady, compute.ErrLendingNotTerminated},
		{"paused", "paused", compute.LifecycleReady, compute.ErrLendingNotTerminated},
		{"terminating", "terminating", compute.LifecycleReady, compute.ErrLendingNotTerminated},
		{"unknown status", "", compute.LifecycleReady, compute.ErrLendingNotTerminated},
		{"terminated deleting", "terminated", compute.LifecycleDeleting, compute.ErrState},
		{"active deleting", "active", compute.LifecycleDeleting, compute.ErrLendingNotTerminated},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			instance := compute.Restore(&compute.Snapshot{Lifecycle: testCase.lifecycle})

			err := instance.CheckAdminDeletion(testCase.lending)
			if !errors.Is(err, testCase.want) {
				t.Fatalf("got %v, want %v", err, testCase.want)
			}
		})
	}
}
