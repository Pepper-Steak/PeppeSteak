package compute

import (
	"context"
	"errors"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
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
	// Resources は VM の大きさを割当台帳の単位で表す。lending が公開する割当ての契約の型。
	Resources = lending.Capacity
	// Host は配置先の候補の提供ホスト。lending が公開する割当ての契約の型。
	Host = lending.PlacementHost
	// Scope identifies a borrower and active members at acceptance time.
	Scope struct {
		Borrower processmanager.BorrowerData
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

// Tx is bound to the request context. Missing objects return application NotFound errors.
type Tx interface {
	operationStore
	allocationLedger
	Scope(ctx context.Context, borrower string, now time.Time) (Scope, error)
	Instance(ctx context.Context, id string) (domain.Snapshot, error)
	// Offer returns the specified template and fixed size, with eligible registered hosts only.
	Offer(ctx context.Context, template, size string) (Offer, error)
	// PublicKeys returns registered SSH keys whose fingerprints are unique across all users.
	PublicKeys(ctx context.Context, userID string) ([]string, error)
	Save(ctx context.Context, state *domain.Snapshot) error
	NewID(kind string) string
}

// allocationLedger reads the lending's remaining resources and reserves placement.
type allocationLedger interface {
	// Lease selects the current lending for creation, or the exact original lending otherwise.
	Lease(ctx context.Context, borrower, lendingID string) (Lease, error)
	// Reserve claims host and borrower capacity and an IP, preferring the lending's spare IPs.
	Reserve(
		ctx context.Context,
		instanceID, lendingID string,
		reservation lending.Reservation,
	) error
}

// operationStore reads progress and records the immutable acceptance receipt.
type operationStore interface {
	processmanager.AcceptanceStore
	// Operation reads current worker progress, independent of the original acceptance receipt.
	Operation(ctx context.Context, id string) (processmanager.OperationView, bool, error)
	// CancelCreation atomically cancels a stopped creation, retaining its steps and failure.
	// A concurrent status change must return ErrConcurrentUpdate. The receipt stays unchanged.
	CancelCreation(ctx context.Context, id string, now time.Time) error
	// SaveOperationKeys snapshots the authorized keys used by the Worker for a new VM.
	SaveOperationKeys(ctx context.Context, operationID string, keys []string) error
}
