package compute

import (
	"context"
	"errors"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

// ErrConcurrentUpdate signals a rolled-back version conflict or duplicate receipt insert.
var ErrConcurrentUpdate = errors.New("compute: concurrent update")

// Store serializes conflicting requests. Commit all writes together or roll them all back.
// Reads through Tx use the same transaction/connection, including identity and ledger reads.
type Store interface {
	Transact(ctx context.Context, apply func(Tx) error) error
}

type (
	// Resources expresses the VM size in ledger units.
	Resources = lending.Capacity
	// Host is a registered placement candidate.
	Host = lending.PlacementHost
	// Scope identifies a borrower and active members at acceptance time.
	Scope struct {
		Borrower lending.BorrowerData
		// Members contains only current members of an approved organization at the transaction time.
		Members []string
	}
)

// Lease provides lending status, remaining quota and eligible IPs.
type Lease struct {
	ID, Status        string
	ExpiresAt         time.Time
	Free              Resources
	SpareIPs, FreeIPs []string
}

// Offer contains the registered template and size placement options.
// Enabled is false for a template the lender disabled (#51); VM creation is then rejected.
// Hosts must contain only hosts with a registered source for the template, in addition to
// the usual eligibility (not in maintenance, etc.). A host without a source is never a
// placement candidate. The real query is implemented in #10.
type Offer struct {
	Size    Resources
	Enabled bool
	Hosts   []Host
}

// Receipt preserves the request and its original acceptance response.
type Receipt struct {
	Request   Command
	Operation lending.OperationView
}

// Tx is bound to the request context. Missing objects return application NotFound errors.
type Tx interface {
	operationStore
	Scope(borrower string, now time.Time) (Scope, error)
	// Lease selects the current lending for creation, or the exact original lending otherwise.
	Lease(borrower, lendingID string) (Lease, error)
	Instance(id string) (domain.Snapshot, error)
	// Offer returns the specified template and fixed size, with eligible registered hosts only.
	Offer(template, size string) (Offer, error)
	// PublicKeys returns registered SSH keys whose fingerprints are unique across all users.
	PublicKeys(userID string) ([]string, error)
	// Reserve claims host and borrower capacity and an IP, preferring the lending's spare IPs.
	Reserve(instanceID, lendingID string, reservation lending.Reservation) error
	Save(state *domain.Snapshot) error
	NewID(kind string) string
}

// operationStore reads progress and records the immutable acceptance receipt.
type operationStore interface {
	// IsOwner reads the current identity role for operation polling.
	IsOwner(userID string) (bool, error)
	Receipt(actor, key string) (Receipt, bool, error)
	// Operation reads current worker progress, independent of the original acceptance receipt.
	Operation(id string) (lending.OperationView, bool, error)
	// CancelCreation atomically cancels a stopped creation, retaining its steps and failure.
	// A concurrent status change must return ErrConcurrentUpdate. The receipt stays unchanged.
	CancelCreation(id string, now time.Time) error
	// Accept saves the global actor/key receipt, pollable Operation and worker key snapshot.
	Accept(receipt *Receipt, keys []string) error
}
