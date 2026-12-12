package lending_test

import (
	"errors"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

type hostFixture struct {
	service *app.HostService
	store   *lendingtest.HostStore
	events  *auditCollector
	owner   appactor.Principal
	alice   appactor.Principal
}

func hostResources(t *testing.T, cpu, memory, storage int) domain.HostResources {
	t.Helper()

	resources, err := domain.NewHostResources(cpu, memory, storage)
	if err != nil {
		t.Fatal(err)
	}

	return resources
}

func newHostFixture(t *testing.T) hostFixture {
	t.Helper()

	store := lendingtest.NewHostStore()

	host, err := domain.RestoreHost("host-1", "9020", hostResources(t, 16, 28672, 400), false, 1)
	if err != nil {
		t.Fatal(err)
	}

	store.Hosts[host.ID()] = host
	store.Allocations[host.ID()] = hostResources(t, 4, 8192, 100)

	access := &lendingtest.Access{
		Profiles: map[string]identity.MeView{
			"owner": {ID: "owner", Role: "owner"},
			"alice": {ID: "alice", Role: "borrower"},
		},
		Borrowers:   map[string]appactor.BorrowerReference{},
		Memberships: map[string][]lendingtest.Membership{},
	}
	clock := &lendingtest.Clock{Time: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)}
	events := &auditCollector{}

	return hostFixture{
		service: app.NewHostService(store, access, clock, events),
		store:   store,
		events:  events,
		owner:   appactor.Principal{UserID: "owner", Role: "owner"},
		alice:   appactor.Principal{UserID: "alice", Role: "borrower"},
	}
}

func capacityCommand(cpu, memory, storage int) app.UpdateHostCommand {
	return app.UpdateHostCommand{
		Capacity:    &app.HostResourcesData{CPUCores: cpu, MemoryMiB: memory, StorageGiB: storage},
		Maintenance: nil,
	}
}

func TestHostListReportsStatusAndAllocation(t *testing.T) {
	t.Parallel()

	env := newHostFixture(t)
	percent := 42.5
	firewall := true
	observedAt := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	env.store.Observations["host-1"] = domain.HostObservation{
		Reachable: true, StorageUsagePercent: &percent, FirewallEnabled: &firewall,
		ObservedAt: observedAt,
	}

	other, err := domain.RestoreHost("host-0", "3070", hostResources(t, 8, 1024, 10), false, 1)
	if err != nil {
		t.Fatal(err)
	}

	env.store.Hosts["host-0"] = other

	views, err := env.service.List(t.Context(), env.owner)
	if err != nil || len(views) != 2 {
		t.Fatalf("views = %+v, err = %v", views, err)
	}

	never := views[0]
	if never.ID != "host-0" || never.Status != "unreachable" || never.ObservedAt != nil ||
		never.StorageUsagePercent != nil || never.FirewallEnabled != nil {
		t.Fatalf("never observed = %+v", never)
	}

	observed := views[1]
	if observed.Status != "online" ||
		observed.Capacity != (app.HostResourcesData{CPUCores: 16, MemoryMiB: 28672, StorageGiB: 400}) ||
		observed.Allocated != (app.HostResourcesData{CPUCores: 4, MemoryMiB: 8192, StorageGiB: 100}) ||
		observed.StorageUsagePercent == nil || *observed.StorageUsagePercent != percent ||
		observed.FirewallEnabled == nil || !*observed.FirewallEnabled ||
		observed.ObservedAt == nil || !observed.ObservedAt.Equal(observedAt) {
		t.Fatalf("observed = %+v", observed)
	}
}

func TestHostAuthorization(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		caller appactor.Principal
		code   string
	}{
		{"unauthenticated", appactor.Principal{}, "auth.unauthenticated"},
		{"borrower", appactor.Principal{UserID: "alice", Role: "borrower"}, "auth.owner_required"},
		{"unknown user", appactor.Principal{UserID: "ghost"}, "auth.unauthenticated"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env := newHostFixture(t)
			command := capacityCommand(8, 8192, 100)

			_, err := env.service.List(t.Context(), test.caller)
			assertCode(t, err, test.code)

			_, err = env.service.Update(t.Context(), test.caller, "host-1", command)
			assertCode(t, err, test.code)

			if env.store.Hosts["host-1"].Version() != 1 {
				t.Fatal("unauthorized update changed the host")
			}

			for _, event := range *env.events {
				if event.Result == outcome.Success() {
					t.Fatalf("success audit for a denied request: %+v", event)
				}
			}
		})
	}
}

func TestHostUpdateCapacityAndMaintenance(t *testing.T) {
	t.Parallel()

	env := newHostFixture(t)
	maintenance := true

	view, err := env.service.Update(t.Context(), env.owner, "host-1", app.UpdateHostCommand{
		Capacity:    &app.HostResourcesData{CPUCores: 4, MemoryMiB: 8192, StorageGiB: 100},
		Maintenance: &maintenance,
	})
	if err != nil {
		t.Fatal(err)
	}

	if view.Status != "maintenance" ||
		view.Capacity != (app.HostResourcesData{CPUCores: 4, MemoryMiB: 8192, StorageGiB: 100}) {
		t.Fatalf("view = %+v", view)
	}

	stored := env.store.Hosts["host-1"]
	if !stored.InMaintenance() || stored.Version() != 2 {
		t.Fatalf("stored = maintenance %v version %d", stored.InMaintenance(), stored.Version())
	}

	if len(*env.events) != 1 {
		t.Fatalf("audit events = %+v", *env.events)
	}

	event := (*env.events)[0]
	if event.Action != "compute_host.update" || event.Target != "host-1" ||
		event.Result != outcome.Success() || event.ActorID != "owner" {
		t.Fatalf("audit event = %+v", event)
	}

	maintenance = false

	view, err = env.service.Update(t.Context(), env.owner, "host-1", app.UpdateHostCommand{
		Capacity: nil, Maintenance: &maintenance,
	})
	if err != nil || view.Status != "unreachable" ||
		view.Capacity.CPUCores != 4 {
		t.Fatalf("view = %+v, err = %v", view, err)
	}
}

func TestHostUpdateErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		id      string
		command app.UpdateHostCommand
		code    string
	}{
		{"not found", "missing", capacityCommand(1, 1, 1), "compute_host.not_found"},
		{"no changes", "host-1", app.UpdateHostCommand{}, "compute_host.no_changes"},
		{"negative", "host-1", capacityCommand(-1, 8192, 100), "compute_host.invalid_capacity"},
		{
			"cpu below",
			"host-1",
			capacityCommand(3, 8192, 100),
			"compute_host.capacity_below_allocated",
		},
		{
			"memory below",
			"host-1",
			capacityCommand(4, 8191, 100),
			"compute_host.capacity_below_allocated",
		},
		{
			"storage below",
			"host-1",
			capacityCommand(4, 8192, 99),
			"compute_host.capacity_below_allocated",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env := newHostFixture(t)

			_, err := env.service.Update(t.Context(), env.owner, test.id, test.command)
			assertCode(t, err, test.code)

			if env.store.Hosts["host-1"].Version() != 1 || len(*env.events) != 0 {
				t.Fatalf("failed update left a trace: %+v", *env.events)
			}
		})
	}
}

func TestHostUpdateAcceptsCapacityEqualToAllocated(t *testing.T) {
	t.Parallel()

	env := newHostFixture(t)

	_, err := env.service.Update(t.Context(), env.owner, "host-1", capacityCommand(4, 8192, 100))
	if err != nil {
		t.Fatal(err)
	}
}

// 容量の変更と同時に VM の予約が確定した場合は、版の競合で読み直す。
// 読み直した割当済みが新しい容量を上回れば、容量の変更は 409 になる。
func TestHostUpdateRejectsCapacityAfterConcurrentReservation(t *testing.T) {
	t.Parallel()

	env := newHostFixture(t)
	env.store.BeforeSave = func() {
		err := env.store.Reserve("host-1", hostResources(t, 1, 1024, 10))
		if err != nil {
			t.Error(err)
		}
	}

	// 4 vCPU は最初の読み取りでは割当済みと等しく通るが、同時の予約で 5 vCPU になる。
	_, err := env.service.Update(t.Context(), env.owner, "host-1", capacityCommand(4, 8192, 100))
	assertCode(t, err, "compute_host.capacity_below_allocated")

	stored := env.store.Hosts["host-1"]
	if stored.Capacity() != hostResources(t, 16, 28672, 400) || len(*env.events) != 0 {
		t.Fatalf("capacity = %+v, audit = %+v", stored.Capacity(), *env.events)
	}
}

func TestHostUpdateRetriesAfterConcurrentReservationWithRoom(t *testing.T) {
	t.Parallel()

	env := newHostFixture(t)
	env.store.BeforeSave = func() {
		err := env.store.Reserve("host-1", hostResources(t, 1, 1024, 10))
		if err != nil {
			t.Error(err)
		}
	}

	view, err := env.service.Update(
		t.Context(),
		env.owner,
		"host-1",
		capacityCommand(8, 16384, 200),
	)
	if err != nil {
		t.Fatal(err)
	}

	if view.Allocated != (app.HostResourcesData{CPUCores: 5, MemoryMiB: 9216, StorageGiB: 110}) ||
		view.Capacity.CPUCores != 8 {
		t.Fatalf("view = %+v", view)
	}
}

func TestHostUpdateGivesUpOnRepeatedConflicts(t *testing.T) {
	t.Parallel()

	env := newHostFixture(t)
	env.store.Failure = domain.ErrVersionConflict

	_, err := env.service.Update(t.Context(), env.owner, "host-1", capacityCommand(8, 16384, 200))
	assertCode(t, err, "request.concurrent_update")
}

func TestHostStorageFailureIsNotMasked(t *testing.T) {
	t.Parallel()

	env := newHostFixture(t)
	env.store.Failure = errStorage

	_, err := env.service.List(t.Context(), env.owner)
	if !errors.Is(err, errStorage) {
		t.Fatalf("err = %v", err)
	}
}
