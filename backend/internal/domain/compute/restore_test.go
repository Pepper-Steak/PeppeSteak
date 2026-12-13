package compute_test

import (
	"errors"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

// mustRestore は、テストが関心を持たない ID と電源の状態を補ってから復元する。
func mustRestore(t *testing.T, given *compute.Snapshot) compute.Instance {
	t.Helper()

	state := *given

	if state.ID == "" {
		state.ID = "vm-1"
	}

	if state.Desired == "" {
		state.Desired = compute.PowerRunning
	}

	if state.Observed == "" {
		state.Observed = compute.PowerUnknown
	}

	instance, err := compute.Restore(&state)
	if err != nil {
		t.Fatalf("Restore(%+v) error = %v", state, err)
	}

	return instance
}

func TestRestoreRejectsInvalidSnapshot(t *testing.T) {
	t.Parallel()

	valid := compute.Snapshot{
		ID: "vm-1", Lifecycle: compute.LifecycleReady,
		Desired: compute.PowerStopped, Observed: compute.PowerUnknown,
	}

	for _, testCase := range []struct {
		name    string
		change  func(*compute.Snapshot)
		wantErr error
	}{
		{name: "valid", change: func(*compute.Snapshot) {}, wantErr: nil},
		{name: "deleting", change: func(s *compute.Snapshot) { s.Lifecycle = compute.LifecycleDeleting }},
		{name: "no id", change: func(s *compute.Snapshot) { s.ID = "" }, wantErr: compute.ErrInvalidSnapshot},
		{
			name:    "unknown lifecycle",
			change:  func(s *compute.Snapshot) { s.Lifecycle = "booting" },
			wantErr: compute.ErrInvalidSnapshot,
		},
		{
			name:    "unknown desired power",
			change:  func(s *compute.Snapshot) { s.Desired = compute.PowerUnknown },
			wantErr: compute.ErrInvalidSnapshot,
		},
		{
			name:    "invalid observed power",
			change:  func(s *compute.Snapshot) { s.Observed = "paused" },
			wantErr: compute.ErrInvalidSnapshot,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			state := valid
			testCase.change(&state)

			_, err := compute.Restore(&state)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Restore() error = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
