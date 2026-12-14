package lending_test

import (
	"errors"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

func TestAllocateSkipsHostsOutOfService(t *testing.T) {
	t.Parallel()

	size := lending.Capacity{Cores: 2, MemoryMiB: 1024, StorageGiB: 16, Instances: 1}
	free := lending.HostCapacity{Cores: 2, MemoryMiB: 1024, StorageGiB: 16}
	excluded := map[string]lending.PlacementHost{
		"maintenance": {ID: "maintenance", Free: free, Maintenance: true, Unreachable: false},
		"unreachable": {ID: "unreachable", Free: free, Maintenance: false, Unreachable: true},
	}

	for name, host := range excluded {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			online := lending.PlacementHost{
				ID:          "online",
				Free:        free,
				Maintenance: false,
				Unreachable: false,
			}
			ledger := lending.AllocationLedger{
				Remaining: size,
				Hosts:     []lending.PlacementHost{host, online},
				SpareIPs:  nil,
				FreeIPs:   []string{"192.0.2.2"},
			}

			reservation, err := ledger.Allocate(size)
			if err != nil || reservation.HostID != "online" {
				t.Fatalf("reservation %+v: %v", reservation, err)
			}

			ledger.Hosts = ledger.Hosts[:1]

			_, err = ledger.Allocate(size)
			if !errors.Is(err, lending.ErrNoHost) {
				t.Fatalf("only an excluded host: %v", err)
			}
		})
	}
}

func TestVMReservation(t *testing.T) {
	t.Parallel()

	size := lending.Capacity{Cores: 2, MemoryMiB: 1024, StorageGiB: 16, Instances: 1}
	ledger := lending.AllocationLedger{
		Remaining: size,
		Hosts: []lending.PlacementHost{
			{ID: "full"},
			{ID: "eligible", Free: lending.HostCapacity{Cores: 2, MemoryMiB: 1024, StorageGiB: 16}},
		},
		SpareIPs: []string{"192.0.2.1"},
		FreeIPs:  []string{"192.0.2.2"},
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

// 提供ホストは台数を数えないので、CPU・メモリ・ディスクが足りれば配置先になる。
func TestAllocateComparesHostResourcesOnly(t *testing.T) {
	t.Parallel()

	size := lending.Capacity{Cores: 2, MemoryMiB: 1024, StorageGiB: 16, Instances: 1}

	for _, testCase := range []struct {
		name string
		free lending.HostCapacity
		want error
	}{
		{"exactly enough", lending.HostCapacity{Cores: 2, MemoryMiB: 1024, StorageGiB: 16}, nil},
		{"too few cores", lending.HostCapacity{Cores: 1, MemoryMiB: 1024, StorageGiB: 16}, lending.ErrNoHost},
		{"too little memory", lending.HostCapacity{Cores: 2, MemoryMiB: 512, StorageGiB: 16}, lending.ErrNoHost},
		{"too little storage", lending.HostCapacity{Cores: 2, MemoryMiB: 1024, StorageGiB: 8}, lending.ErrNoHost},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ledger := lending.AllocationLedger{
				Remaining: size,
				Hosts:     []lending.PlacementHost{{ID: "host", Free: testCase.free}},
				SpareIPs:  nil,
				FreeIPs:   []string{"192.0.2.2"},
			}

			_, err := ledger.Allocate(size)
			if !errors.Is(err, testCase.want) {
				t.Fatalf("error = %v, want %v", err, testCase.want)
			}
		})
	}
}
