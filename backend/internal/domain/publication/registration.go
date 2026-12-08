package publication

import (
	"errors"
	"slices"
	"strings"
	"time"
)

// Registration errors separate invalid input from unavailable or conflicting resources.
var (
	ErrReservedPublicName = errors.New("publication: reserved public name")
	ErrPublicNameOccupied = errors.New("publication: public name is unavailable")
	ErrNameQuotaExceeded  = errors.New("publication: public name quota exceeded")
	ErrNameQuotaUnknown   = errors.New("publication: public name quota is unavailable")
	ErrInvalidInstance    = errors.New("publication: missing instance ID")
	ErrInvalidPort        = errors.New("publication: port must be between 1 and 65535")
)

// NewPublicName validates a proposed label with the documented and configured reserved names.
func NewPublicName(label string, reserved []string) (PublicName, error) {
	documented := []string{"jump", "stg", "www", "mail", "admin", "api"}
	if slices.Contains(documented, label) || slices.Contains(reserved, label) {
		return PublicName{}, ErrReservedPublicName
	}

	return RestorePublicName(label, InUse)
}

// NameClaim describes the saved state of a name. The zero value represents an unclaimed label.
type NameClaim struct {
	Name         PublicName
	LendingID    string
	CoolingUntil time.Time
}

// NameQuota counts all in-use and held names, including registrations awaiting a Worker.
type NameQuota struct {
	Limit int
	Used  int
}

// CheckRegistration reports whether registration needs one more slot in the lending quota.
func (claim *NameClaim) CheckRegistration(
	lendingID string,
	quota *NameQuota,
	now time.Time,
) (bool, error) {
	reserve := true

	switch status := claim.Name.Status(); status {
	case InUse:
		return false, ErrPublicNameOccupied
	case Held:
		if claim.LendingID != lendingID {
			return false, ErrPublicNameOccupied
		}

		reserve = false
	case Cooling:
		if claim.CoolingUntil.IsZero() || now.Before(claim.CoolingUntil) {
			return false, ErrPublicNameOccupied
		}
	default:
		if status != "" {
			return false, ErrPublicNameOccupied
		}
	}

	if quota == nil || quota.Limit < 0 || quota.Used < 0 {
		return false, ErrNameQuotaUnknown
	}

	if quota.Used > quota.Limit || (reserve && quota.Used == quota.Limit) {
		return false, ErrNameQuotaExceeded
	}

	return reserve, nil
}

// EndpointTarget is the VM and TCP port selected by the borrower.
type EndpointTarget struct {
	InstanceID string
	Port       int
}

// Validate checks the target values independently of inventory and access.
func (target EndpointTarget) Validate() error {
	if strings.TrimSpace(target.InstanceID) == "" {
		return ErrInvalidInstance
	}

	if target.Port < 1 || target.Port > 65535 {
		return ErrInvalidPort
	}

	return nil
}

// NewEndpoint records a newly accepted request with independently unconfirmed external parts.
func NewEndpoint(
	id EndpointID,
	name PublicName,
	target EndpointTarget,
	operationID string,
) (Endpoint, error) {
	err := target.Validate()
	if err != nil {
		return Endpoint{}, err
	}

	if name.Status() != InUse || operationID == "" {
		return Endpoint{}, ErrInvalidEndpoint
	}

	return RestoreEndpoint(&EndpointSnapshot{
		ID: id, PublicName: name.Name(), InstanceID: target.InstanceID, Port: target.Port,
		DNS: Pending, Route: Pending, TLS: Pending, ObservedAt: time.Time{},
		ActiveOperationID: operationID,
	})
}
