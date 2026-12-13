package compute_test

import (
	"errors"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

func TestCheckAdminDeletion(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name      string
		lending   compute.LendingProgress
		lifecycle compute.Lifecycle
		want      error
	}{
		{"terminated ready", compute.LendingEnded, compute.LifecycleReady, nil},
		{"terminated creating", compute.LendingEnded, compute.LifecycleCreating, nil},
		{"terminated first boot", compute.LendingEnded, compute.LifecycleAwaitingFirstBoot, nil},
		{"active", compute.LendingOngoing, compute.LifecycleReady, compute.ErrLendingNotTerminated},
		{"paused", compute.LendingOngoing, compute.LifecycleReady, compute.ErrLendingNotTerminated},
		{"terminating", compute.LendingOngoing, compute.LifecycleReady, compute.ErrLendingNotTerminated},
		{"unknown status", compute.LendingOngoing, compute.LifecycleReady, compute.ErrLendingNotTerminated},
		{"terminated deleting", compute.LendingEnded, compute.LifecycleDeleting, compute.ErrState},
		{"active deleting", compute.LendingOngoing, compute.LifecycleDeleting, compute.ErrLendingNotTerminated},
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
