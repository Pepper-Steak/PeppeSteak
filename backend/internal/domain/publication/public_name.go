// Package publication models the resources used to publish services.
package publication

import (
	"errors"
	"strings"
	"time"
)

// PublicNameStatus describes the ownership state of a public name (D-22).
type PublicNameStatus string

// Public name states stored by the publication inventory.
const (
	InUse   PublicNameStatus = "in_use"
	Held    PublicNameStatus = "held"
	Cooling PublicNameStatus = "cooling"
)

// ErrInvalidPublicName indicates an invalid persisted label or state.
var ErrInvalidPublicName = errors.New("publication: invalid public name")

// PublicName is identified by its normalized DNS label.
type PublicName struct {
	name   string
	status PublicNameStatus
}

// RestorePublicName reconstructs an existing name from the publication inventory.
func RestorePublicName(name string, status PublicNameStatus) (PublicName, error) {
	if !validLabel(name) || (status != InUse && status != Held && status != Cooling) {
		return PublicName{}, ErrInvalidPublicName
	}

	return PublicName{name: name, status: status}, nil
}

// Name returns the DNS label.
func (name PublicName) Name() string { return name.name }

// Status returns the current ownership state.
func (name PublicName) Status() PublicNameStatus { return name.status }

// ListedForBorrower reports whether the borrower can see this name in their inventory.
func (name PublicName) ListedForBorrower() bool {
	return name.status == InUse || name.status == Held
}

// CheckRemoval verifies that the name is still in use for the endpoint's lending.
func (claim *NameClaim) CheckRemoval(lendingID string) error {
	if lendingID == "" || claim.LendingID != lendingID || claim.Name.status != InUse {
		return ErrPublicNameOccupied
	}

	return nil
}

// HoldAfterRemoval keeps a name allocated to the same lending after confirmed removal.
func (claim *NameClaim) HoldAfterRemoval(lendingID string) error {
	err := claim.CheckRemoval(lendingID)
	if err != nil {
		return err
	}

	claim.Name.status = Held

	return nil
}

// StartCooling keeps the claim after lending ends. An unknown deadline keeps it unavailable.
func (claim *NameClaim) StartCooling(lendingID string, until time.Time) error {
	if lendingID == "" || claim.LendingID != lendingID || !claim.Name.ListedForBorrower() {
		return ErrPublicNameOccupied
	}

	claim.Name.status = Cooling
	claim.CoolingUntil = until

	return nil
}

func validLabel(name string) bool {
	if name == "" || len(name) > 63 || strings.HasPrefix(name, "xn--") ||
		name[0] == '-' || name[len(name)-1] == '-' {
		return false
	}

	for _, char := range name {
		if char != '-' && (char < 'a' || char > 'z') && (char < '0' || char > '9') {
			return false
		}
	}

	return true
}
