package compute_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

func validCreation() compute.Creation {
	return compute.Creation{
		ID: "vm-1", Name: "demo", TemplateID: "linux", SizeID: "small",
		BorrowerID: "alice", BorrowerKind: "user", LendingID: "lease",
		OperationID: "create-op", LookupEnabled: true,
		CreatedAt: time.Unix(100, 0).UTC(),
	}
}

func TestCreateVM(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name    string
		change  func(*compute.Creation)
		wantErr error
	}{
		{name: "valid", change: func(*compute.Creation) {}, wantErr: nil},
		{name: "blank name", change: func(c *compute.Creation) { c.Name = " " }, wantErr: compute.ErrInvalid},
		{
			name:    "name at limit",
			change:  func(c *compute.Creation) { c.Name = strings.Repeat("あ", 63) },
			wantErr: nil,
		},
		{
			name:    "name over limit",
			change:  func(c *compute.Creation) { c.Name = strings.Repeat("a", 64) },
			wantErr: compute.ErrInvalid,
		},
		{name: "no template", change: func(c *compute.Creation) { c.TemplateID = "" }, wantErr: compute.ErrInvalid},
		{name: "no size", change: func(c *compute.Creation) { c.SizeID = "" }, wantErr: compute.ErrInvalid},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			creation := validCreation()
			testCase.change(&creation)

			instance, err := compute.CreateVM(&creation)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("CreateVM() error = %v, want %v", err, testCase.wantErr)
			}

			if err != nil {
				return
			}

			state := instance.Snapshot()
			if state.Lifecycle != compute.LifecycleCreating ||
				state.Desired != compute.PowerRunning || state.Observed != compute.PowerUnknown ||
				state.ActiveOperationID != creation.OperationID || state.HostID != "" ||
				state.IPAddress != "" || !state.LookupEnabled {
				t.Fatalf("CreateVM() state = %+v", state)
			}

			id, creating := instance.ActiveCreation()
			if !creating || id != creation.OperationID {
				t.Fatalf(
					"ActiveCreation() = %q, %v; want %q, true",
					id,
					creating,
					creation.OperationID,
				)
			}
		})
	}
}

func TestAssignPlacement(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name          string
		lifecycle     compute.Lifecycle
		host, address string
		wantErr       error
	}{
		{"creating", compute.LifecycleCreating, "host-1", "192.0.2.10", nil},
		{"without host", compute.LifecycleCreating, "", "192.0.2.10", compute.ErrState},
		{"without address", compute.LifecycleCreating, "host-1", "", compute.ErrState},
		{"already ready", compute.LifecycleReady, "host-1", "192.0.2.10", compute.ErrState},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			instance := compute.Restore(
				&compute.Snapshot{ID: "vm-1", Lifecycle: testCase.lifecycle},
			)

			err := instance.AssignPlacement(testCase.host, testCase.address)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("AssignPlacement() error = %v, want %v", err, testCase.wantErr)
			}

			state := instance.Snapshot()
			if err == nil &&
				(state.HostID != testCase.host || state.IPAddress != testCase.address) {
				t.Fatalf("AssignPlacement() state = %+v", state)
			}
		})
	}
}

func TestActiveCreation(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name         string
		lifecycle    compute.Lifecycle
		operationID  string
		wantCreating bool
	}{
		{"creating", compute.LifecycleCreating, "create-op", true},
		{"awaiting first boot", compute.LifecycleAwaitingFirstBoot, "create-op", true},
		{"creation finished", compute.LifecycleAwaitingFirstBoot, "", false},
		{"ready with power operation", compute.LifecycleReady, "power-op", false},
		{"deleting", compute.LifecycleDeleting, "delete-op", false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			instance := compute.Restore(&compute.Snapshot{
				ID: "vm-1", Lifecycle: testCase.lifecycle, ActiveOperationID: testCase.operationID,
			})

			id, creating := instance.ActiveCreation()
			if creating != testCase.wantCreating || (creating && id != testCase.operationID) {
				t.Fatalf(
					"ActiveCreation() = %q, %v; want creating=%v",
					id,
					creating,
					testCase.wantCreating,
				)
			}
		})
	}
}

func TestLifecycleConnectable(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		lifecycle compute.Lifecycle
		want      bool
	}{
		{compute.LifecycleCreating, false},
		{compute.LifecycleAwaitingFirstBoot, true},
		{compute.LifecycleReady, true},
		{compute.LifecycleDeleting, false},
		{compute.Lifecycle("unknown"), false},
	} {
		t.Run(string(testCase.lifecycle), func(t *testing.T) {
			t.Parallel()

			if got := testCase.lifecycle.Connectable(); got != testCase.want {
				t.Fatalf("Connectable() = %v, want %v", got, testCase.want)
			}
		})
	}
}
