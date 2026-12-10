package processmanager

import (
	"context"
	"errors"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/processmanager"
)

// ErrRetryConflict means a version or unique-key conflict rolled back the transaction.
var ErrRetryConflict = errors.New("operation retry: concurrent update")

// RetryRecord is the current progress and its optimistic concurrency version.
type RetryRecord struct {
	View    OperationView
	Version uint64
}

// RetryReceipt records the routed command and its immutable original response.
type RetryReceipt struct {
	Command   string
	Operation OperationView
}

// RetryChange applies just the transition. The adapter clears the failure and resets only
// the selected step's status to pending. It preserves attempts, task IDs and confirmed results.
type RetryChange struct {
	OperationID     string
	ExpectedVersion uint64
	Transition      domain.RetryTransition
	CancelBeforeRun bool
}

// RetryStore provides a read before identity checks and a short write transaction.
type RetryStore interface {
	DetailReader
	TransactRetry(ctx context.Context, apply func(RetryTx) error) error
}

// RetryTx commits the authorized progress update and receipt together. The lending read
// participates in the same serialization boundary. UpdateRetry compares the same version
// used by worker updates and interrupted VM creation cancellation, then increments it.
// A blocked retry is still pending. The Worker cancels it without executing the step and
// also checks current lending state again before running any step.
type RetryTx interface {
	ReadForRetry(ctx context.Context, id string) (RetryRecord, bool, error)
	LendingProgress(ctx context.Context, lendingID string) (domain.LendingProgress, error)
	// FindRetryReceipt reads the actor/key namespace shared by mutation acceptance records.
	// An entry for a different command must be returned so the service can reject reuse.
	FindRetryReceipt(ctx context.Context, actorID, key string) (RetryReceipt, bool, error)
	UpdateRetry(ctx context.Context, change RetryChange) error
	AddRetryReceipt(ctx context.Context, actorID, key string, receipt *RetryReceipt) error
}
