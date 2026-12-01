package lending

import (
	"errors"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

type (
	// Capacity exposes the lending domain allocation contract to compute.
	Capacity = domain.Capacity
	// PlacementHost exposes the lending domain allocation contract to compute.
	PlacementHost = domain.PlacementHost
	// Reservation exposes the lending domain allocation contract to compute.
	Reservation = domain.Reservation
	// AllocationLedger exposes the lending domain allocation contract to compute.
	AllocationLedger = domain.AllocationLedger
)

// AllocateVM applies the ledger rules and reports exhausted capacity as a conflict.
func AllocateVM(ledger *AllocationLedger, amount Capacity) (Reservation, error) {
	reservation, err := ledger.Allocate(amount)
	if err == nil {
		return reservation, nil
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
