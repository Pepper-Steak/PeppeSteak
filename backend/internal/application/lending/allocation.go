package lending

import (
	"errors"
	"slices"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// Capacity は割当台帳で数える資源の量。
type Capacity struct{ Cores, MemoryMiB, StorageGiB, Instances int }

// HostCapacity は提供ホストの空き。ホストは台数を数えない。
type HostCapacity struct{ Cores, MemoryMiB, StorageGiB int }

// PlacementHost はテンプレートを置ける提供ホストと、その空き。保守中と未到達のホストには置かない。
type PlacementHost struct {
	ID          string
	Free        HostCapacity
	Maintenance bool
	Unreachable bool
}

// Reservation は VM に予約したホスト・IP・資源。
type Reservation struct {
	HostID, IPAddress string
	Amount            Capacity
}

// Allocation は1つの貸出の残りと配置先の候補。SpareIPs はその貸出の予備の IP、FreeIPs は
// 予約・使用中・冷却中を除いた IP。
type Allocation struct {
	Remaining         Capacity
	Hosts             []PlacementHost
	SpareIPs, FreeIPs []string
}

// AllocateVM は割当台帳の規則で VM の予約を決める。資源・ホスト・IP が足りなければ 409 を返す。
func AllocateVM(allocation *Allocation, amount Capacity) (Reservation, error) {
	hosts := make([]domain.PlacementHost, 0, len(allocation.Hosts))
	for _, host := range allocation.Hosts {
		hosts = append(hosts, domain.PlacementHost{
			ID:          host.ID,
			Free:        domain.HostCapacity(host.Free),
			Maintenance: host.Maintenance,
			Unreachable: host.Unreachable,
		})
	}

	ledger := domain.AllocationLedger{
		Remaining: domain.Capacity(allocation.Remaining),
		Hosts:     hosts,
		SpareIPs:  slices.Clone(allocation.SpareIPs),
		FreeIPs:   slices.Clone(allocation.FreeIPs),
	}

	reservation, err := ledger.Allocate(domain.Capacity(amount))
	if err == nil {
		return Reservation{
			HostID:    reservation.HostID,
			IPAddress: reservation.IPAddress,
			Amount:    Capacity(reservation.Amount),
		}, nil
	}

	code := "host.insufficient_capacity"
	if errors.Is(err, domain.ErrQuotaExceeded) {
		code = "lending.quota_exceeded"
	}

	if errors.Is(err, domain.ErrNoIP) {
		code = "lending.no_available_ip"
	}

	return Reservation{}, apperror.New(
		apperror.KindConflict,
		code,
		"insufficient allocatable resources",
	)
}
