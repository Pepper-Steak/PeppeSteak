// Package publication provides use cases for publication resources.
package publication

import (
	"context"
	"errors"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

// ErrConcurrentUpdate signals an aborted name, lending quota, or receipt write conflict.
var ErrConcurrentUpdate = errors.New("publication: concurrent update")

// RegistrationAccess reads the current caller and the borrower they can act for.
// These reads run before or after a registration transaction, never on a second connection within it.
type RegistrationAccess interface {
	ActingBorrower(
		ctx context.Context,
		userID, borrowerID string,
		now time.Time,
	) (identity.BorrowerReference, error)
	GetMe(ctx context.Context, caller identity.Principal) (identity.MeView, error)
}

// RegistrationStore serializes conflicting reservations and atomically rolls back on error.
type RegistrationStore interface {
	Transact(ctx context.Context, apply func(RegistrationTx) error) error
}

// RegistrationTx reads a transactional snapshot and saves a registration.
// Missing lendings and instances return NotFound with no ownership information.
type RegistrationTx interface {
	Lending(ctx context.Context, borrower identity.BorrowerReference) (RegistrationLending, error)
	Instance(ctx context.Context, id string) (RegistrationInstance, error)
	// Name returns a zero claim for a label that has never been reserved or has been released.
	Name(ctx context.Context, label string) (domain.NameClaim, error)
	// FindReceipt uses the global actor/key scope across mutation kinds. The operation view is immutable.
	FindReceipt(ctx context.Context, actor, key string) (RegistrationReceipt, bool, error)
	// FindOperation reads the current publication operation, or found=false outside publication.
	FindOperation(ctx context.Context, id string) (lending.OperationView, bool, error)
	NewID(kind string) string
	// Register persists the name as in use, reserves quota if needed, and writes the endpoint,
	// pending Operation and receipt. Name, quota and global receipt conflicts must either be
	// serialized or return ErrConcurrentUpdate so the entire command can be re-evaluated.
	Register(ctx context.Context, acceptance *Registration) error
}

// RegistrationLending is the relevant lending state. A nil quota means no limit is configured.
type RegistrationLending struct {
	ID        string
	Borrower  identity.BorrowerReference
	Status    string
	ExpiresAt time.Time
	Quota     *domain.NameQuota
}

// RegistrationInstance identifies a VM's saved owner and original lending.
type RegistrationInstance struct {
	Borrower  identity.BorrowerReference
	LendingID string
}

// RegistrationReceipt binds the original request to its acceptance response.
type RegistrationReceipt struct {
	Command   CreateEndpointCommand
	Operation lending.OperationView
}

// Registration contains the changes that must be committed together.
type Registration struct {
	Key          string
	Receipt      RegistrationReceipt
	Name         domain.PublicName
	Endpoint     domain.Endpoint
	ReserveQuota bool
}
