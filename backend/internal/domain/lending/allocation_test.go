package lending_test

import (
	"errors"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

func TestAllocateSkipsMaintenanceHosts(t *testing.T) {
	t.Parallel()

	size := lending.Capacity{Cores: 2, MemoryMiB: 1024, StorageGiB: 16, Instances: 1}
	ledger := lending.AllocationLedger{
		Remaining: size,
		Hosts: []lending.PlacementHost{
			{ID: "maintenance", Free: size, Maintenance: true},
			{ID: "online", Free: size},
		},
		FreeIPs: []string{"192.0.2.2"},
	}

	reservation, err := ledger.Allocate(size)
	if err != nil || reservation.HostID != "online" {
		t.Fatalf("reservation %+v: %v", reservation, err)
	}

	ledger.Hosts = ledger.Hosts[:1]

	_, err = ledger.Allocate(size)
	if !errors.Is(err, lending.ErrNoHost) {
		t.Fatalf("only a maintenance host: %v", err)
	}
}

func TestVMReservation(t *testing.T) {
	t.Parallel()

	size := lending.Capacity{Cores: 2, MemoryMiB: 1024, StorageGiB: 16, Instances: 1}
	ledger := lending.AllocationLedger{
		Remaining: size,
		Hosts:     []lending.PlacementHost{{ID: "full"}, {ID: "eligible", Free: size}},
		SpareIPs:  []string{"192.0.2.1"},
		FreeIPs:   []string{"192.0.2.2"},
	}

	reservation, err := ledger.Allocate(size)
	if err != nil || reservation.HostID != "eligible" || reservation.IPAddress != "192.0.2.1" {
		t.Fatalf("reservation %+v: %v", reservation, err)
	}

	ledger.SpareIPs = nil

	reservation, err = ledger.Allocate(size)
	if err != nil || reservation.IPAddress != "192.0.2.2" {
		t.Fatalf("free pool: %+v, %v", reservation, err)
	}

	ledger.FreeIPs = nil

	_, err = ledger.Allocate(size)
	if !errors.Is(err, lending.ErrNoIP) {
		t.Fatalf("exhausted pool: %v", err)
	}
}
