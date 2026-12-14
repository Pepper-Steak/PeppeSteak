package publication

import (
	"context"
	"errors"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/authorization"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

// ErrConcurrentUpdate signals an aborted publication write conflict.
var ErrConcurrentUpdate = errors.New("publication: concurrent update")

// RegistrationAccess reads the current caller and the borrower they can act for.
// These reads run before or after a registration transaction, never on a second connection within it.
type RegistrationAccess interface {
	authorization.Lenders
	authorization.Borrowers
}

// RegistrationStore serializes conflicting reservations and atomically rolls back on error.
type RegistrationStore interface {
	Transact(ctx context.Context, apply func(RegistrationTx) error) error
}

// RegistrationTx reads a transactional snapshot and accepts publication mutations.
// Missing lendings and instances return NotFound with no ownership information.
type RegistrationTx interface {
	processmanager.AcceptanceStore
	Lending(ctx context.Context, borrower appactor.BorrowerReference) (RegistrationLending, error)
	// LendingByID reads the original lending even when the borrower has a newer one.
	LendingByID(ctx context.Context, id string) (RegistrationLending, error)
	Instance(ctx context.Context, id string) (RegistrationInstance, error)
	// Endpoint returns NotFound for missing endpoints. Pending removals remain visible here.
	Endpoint(ctx context.Context, id domain.EndpointID) (RemovalEndpoint, error)
	// Name returns a zero claim for a label that has never been reserved or has been released.
	Name(ctx context.Context, label string) (domain.NameClaim, error)
	// FindOperation reads the current publication operation, or found=false outside publication.
	FindOperation(ctx context.Context, id string) (processmanager.OperationView, bool, error)
	NewID(kind string) string
	// Register persists the name as in use, reserves quota if needed, and writes the endpoint.
	// Name and quota conflicts must either be serialized or return ErrConcurrentUpdate so the
	// entire command can be re-evaluated. AddReceipt persists the Operation and replay receipt.
	Register(ctx context.Context, registration *Registration) error
	// ScheduleRemoval replaces only the endpoint's active operation. AddReceipt persists the
	// Operation and replay receipt in the same transaction. It must serialize with changes to
	// the endpoint, lending, name or receipt, or return ErrConcurrentUpdate. The name, quota
	// and VM are retained.
	ScheduleRemoval(ctx context.Context, removal *EndpointRemoval) error
}

// RegistrationLending is the relevant lending state. A nil quota means no limit is configured.
type RegistrationLending struct {
	ID        string
	Borrower  appactor.BorrowerReference
	Status    string
	ExpiresAt time.Time
	Quota     *domain.NameQuota
}

// RegistrationInstance identifies a VM's saved owner and original lending.
type RegistrationInstance struct {
	Borrower  appactor.BorrowerReference
	LendingID string
}

// RemovalEndpoint identifies the owning borrower and original lending of a stored endpoint.
type RemovalEndpoint struct {
	Endpoint  domain.Endpoint
	Borrower  appactor.BorrowerReference
	LendingID string
}

// Registration contains the changes that must be committed together. Claim is the name as the
// lending now holds it, Borrower owns the endpoint, and ReserveQuota uses one more slot of the
// lending that holds the claim. The store saves these values without deciding anything.
type Registration struct {
	Claim        domain.NameClaim
	Endpoint     domain.Endpoint
	Borrower     appactor.BorrowerReference
	ReserveQuota bool
}

// EndpointRemoval updates one endpoint in the current transaction.
type EndpointRemoval struct {
	Endpoint domain.Endpoint
}
