package lending_test

import (
	"errors"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

func hostResources(t *testing.T, cpu, memory, storage int) lending.HostResources {
	t.Helper()

	resources, err := lending.NewHostResources(cpu, memory, storage)
	if err != nil {
		t.Fatal(err)
	}

	return resources
}

func newHost(t *testing.T) lending.ComputeHost {
	t.Helper()

	host, err := lending.RestoreHost("host-1", "9020", hostResources(t, 16, 28672, 400), false, 1)
	if err != nil {
		t.Fatal(err)
	}

	return host
}

func TestNewHostResourcesRejectsNegative(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name    string
		cores   int
		memory  int
		storage int
	}{
		{name: "negative cores", cores: -1},
		{name: "negative memory", memory: -1},
		{name: "negative storage", storage: -1},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := lending.NewHostResources(testCase.cores, testCase.memory, testCase.storage)
			if !errors.Is(err, lending.ErrInvalidHostResources) {
				t.Fatalf(
					"resources = (%d, %d, %d): err = %v",
					testCase.cores,
					testCase.memory,
					testCase.storage,
					err,
				)
			}
		})
	}

	_, err := lending.NewHostResources(0, 0, 0)
	if err != nil {
		t.Fatalf("zero: %v", err)
	}
}

func TestRestoreHostValidates(t *testing.T) {
	t.Parallel()

	capacity := hostResources(t, 1, 1, 1)

	for name, args := range map[string]struct {
		id      lending.HostID
		name    string
		version int
	}{
		"empty id":   {"", "host", 1},
		"empty name": {"h", "", 1},
		"version":    {"h", "host", 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := lending.RestoreHost(args.id, args.name, capacity, false, args.version)
			if !errors.Is(err, lending.ErrInvalidHost) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestChangeCapacityAgainstAllocated(t *testing.T) {
	t.Parallel()

	allocated := hostResources(t, 4, 8192, 100)

	tests := []struct {
		name     string
		capacity lending.HostResources
		wantErr  error
	}{
		{"equal is allowed", hostResources(t, 4, 8192, 100), nil},
		{"larger is allowed", hostResources(t, 8, 16384, 200), nil},
		{"cpu below", hostResources(t, 3, 8192, 100), lending.ErrCapacityBelowAllocated},
		{"memory below", hostResources(t, 4, 8191, 100), lending.ErrCapacityBelowAllocated},
		{"storage below", hostResources(t, 4, 8192, 99), lending.ErrCapacityBelowAllocated},
		{"zero while allocated", hostResources(t, 0, 0, 0), lending.ErrCapacityBelowAllocated},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			host := newHost(t)

			changed, err := host.ChangeCapacity(test.capacity, allocated)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("err = %v, want %v", err, test.wantErr)
			}

			if test.wantErr == nil && changed.Capacity() != test.capacity {
				t.Fatalf("capacity = %+v", changed.Capacity())
			}

			if host.Capacity() != hostResources(t, 16, 28672, 400) {
				t.Fatal("original host was modified")
			}
		})
	}
}

func TestMaintenanceToggle(t *testing.T) {
	t.Parallel()

	host := newHost(t)

	inMaintenance := host.SetMaintenance(true)
	if !inMaintenance.InMaintenance() || host.InMaintenance() {
		t.Fatalf("set: new=%v original=%v", inMaintenance.InMaintenance(), host.InMaintenance())
	}

	if !inMaintenance.SetMaintenance(true).InMaintenance() {
		t.Fatal("setting twice must stay in maintenance")
	}

	if inMaintenance.SetMaintenance(false).InMaintenance() {
		t.Fatal("clear did not leave maintenance")
	}
}

func TestStatusFor(t *testing.T) {
	t.Parallel()

	reachable := &lending.HostObservation{Reachable: true}
	unreachable := &lending.HostObservation{Reachable: false}
	host := newHost(t)

	tests := []struct {
		name        string
		maintenance bool
		observation *lending.HostObservation
		want        lending.HostStatus
	}{
		{"reachable", false, reachable, lending.HostOnline},
		{"unreachable", false, unreachable, lending.HostUnreachable},
		{"never observed", false, nil, lending.HostUnreachable},
		{"maintenance wins over reachable", true, reachable, lending.HostMaintenance},
		{"maintenance wins over unreachable", true, unreachable, lending.HostMaintenance},
		{"maintenance wins without observation", true, nil, lending.HostMaintenance},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := host.SetMaintenance(test.maintenance).StatusFor(test.observation)
			if got != test.want {
				t.Errorf("status = %s, want %s", got, test.want)
			}
		})
	}

	if lending.HostStatus(0).String() != "" {
		t.Fatal("unknown status must have no name")
	}
}
