package lending

import "errors"

type (
	// Capacity measures resources remaining after existing reservations.
	Capacity struct{ Cores, MemoryMiB, StorageGiB, Instances int }
	// HostCapacity は提供ホストの空き。ホストは台数を数えない。
	HostCapacity struct{ Cores, MemoryMiB, StorageGiB int }
	// PlacementHost describes a registered host eligible for the template.
	// Maintenance marks a host the lender took out of service (D-49). Unreachable marks a host
	// whose Proxmox API the Worker has not reached yet or failed to reach on its last observation;
	// the adapter must set it from the stored observation. Neither kind of host receives new VMs.
	PlacementHost struct {
		ID          string
		Free        HostCapacity
		Maintenance bool
		Unreachable bool
	}
)

// Reservation identifies the resources and IP claimed by a VM.
type Reservation struct {
	HostID, IPAddress string
	Amount            Capacity
}

// AllocationLedger is the locked projection for one lending and the eligible template hosts.
// SpareIPs belong to that lending. FreeIPs excludes reserved, in-use and cooling addresses.
type AllocationLedger struct {
	Remaining         Capacity
	Hosts             []PlacementHost
	SpareIPs, FreeIPs []string
}

// Placement errors indicate which resource pool was exhausted.
var (
	ErrNoHost = errors.New("insufficient host capacity")
	ErrNoIP   = errors.New("no available IP")
)

func (c Capacity) fits(free Capacity) bool {
	return c.Cores > 0 && c.MemoryMiB > 0 && c.StorageGiB > 0 && c.Instances == 1 &&
		c.Cores <= free.Cores && c.MemoryMiB <= free.MemoryMiB &&
		c.StorageGiB <= free.StorageGiB && c.Instances <= free.Instances
}

func (c Capacity) fitsHost(free HostCapacity) bool {
	return c.Cores <= free.Cores && c.MemoryMiB <= free.MemoryMiB && c.StorageGiB <= free.StorageGiB
}

// Allocate selects a reservation to persist before releasing the transaction lock.
func (l *AllocationLedger) Allocate(amount Capacity) (Reservation, error) {
	if !amount.fits(l.Remaining) {
		return Reservation{}, ErrQuotaExceeded
	}

	var address string

	switch {
	case len(l.SpareIPs) > 0:
		address = l.SpareIPs[0]
	case len(l.FreeIPs) > 0:
		address = l.FreeIPs[0]
	default:
		return Reservation{}, ErrNoIP
	}

	if address == "" {
		return Reservation{}, ErrNoIP
	}

	for _, host := range l.Hosts {
		if host.ID != "" && !host.Maintenance && !host.Unreachable && amount.fitsHost(host.Free) {
			return Reservation{HostID: host.ID, IPAddress: address, Amount: amount}, nil
		}
	}

	return Reservation{}, ErrNoHost
}
