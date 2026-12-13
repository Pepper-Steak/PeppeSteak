// Package processmanager owns Operation read models and persistence contracts.
package processmanager

import (
	"context"
	"encoding/json"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
)

// BorrowerData identifies the owner of an Operation by kind and ID.
type BorrowerData struct {
	Kind string
	ID   string
}

// OperationStepView is a saved step in execution order.
type OperationStepView struct {
	Name   string
	Status string
}

// OperationFailureView contains only the public failure code and its step.
type OperationFailureView struct {
	Step string
	Code string
}

// OperationView is the shared snapshot of acceptance or current progress.
// An empty RequestedBy identifies an Operation started by the Worker.
type OperationView struct {
	ID          string
	Kind        string
	TargetType  string
	TargetID    string
	Borrower    BorrowerData
	LendingID   string
	RequestedBy string
	Status      string
	Steps       []OperationStepView
	Failure     *OperationFailureView
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// DetailReader returns a snapshot and reports false only when the ID is missing.
type DetailReader interface {
	FindOperation(
		ctx context.Context,
		caller appactor.Principal,
		id string,
	) (OperationView, bool, error)
}

// Store returns current progress independently of the immutable acceptance receipt.
// Each returned step has its persisted status and contractual execution order.
type Store interface {
	FindOperationRecord(ctx context.Context, id string) (OperationView, bool, error)
	ListOperations(ctx context.Context, borrower BorrowerData) ([]OperationView, error)
}

// Access reads current identity and membership information outside Operation transactions.
type Access interface {
	GetMe(ctx context.Context, caller appactor.Principal) (identity.MeView, error)
	ActingBorrower(
		ctx context.Context,
		userID, borrowerID string,
		now time.Time,
	) (appactor.BorrowerReference, error)
}

// RequestIdentity is the normalized command used to detect idempotency key reuse.
type RequestIdentity string

// NewRequestIdentity encodes command parts with an unambiguous JSON array.
func NewRequestIdentity(parts ...string) RequestIdentity {
	encoded, err := json.Marshal(parts)
	if err != nil {
		panic(err)
	}

	return RequestIdentity(encoded)
}

// Receipt keeps the original request and accepted Operation separate from later progress.
type Receipt struct {
	ActorID   string
	Key       string
	Request   RequestIdentity
	Operation OperationView
}

// AcceptanceStore is implemented on the same transaction as the business change.
// The adapter must enforce unique actor/key pairs and Operation IDs.
type AcceptanceStore interface {
	FindReceipt(ctx context.Context, actorID, key string) (Receipt, bool, error)
	AddReceipt(ctx context.Context, receipt *Receipt) error
}

// ValidateReplay compares the normalized request identity and preserves the caller's established detail.
func ValidateReplay(receipt *Receipt, request RequestIdentity, detail string) error {
	if receipt.Request == request {
		return nil
	}

	return apperror.Invalid("Idempotency-Key", apperror.CodeIdempotencyMismatch, detail)
}
