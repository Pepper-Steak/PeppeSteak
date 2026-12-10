package processmanager

import (
	"context"
	"errors"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/processmanager"
)

const retryCommand = "retry_operation"

// Retrier authorizes and accepts a retry of a saved operation.
type Retrier struct {
	store  RetryStore
	access Access
	now    func() time.Time
}

// NewRetrier wires the retry ports. An unconnected store returns the shared unavailable error.
func NewRetrier(store RetryStore, access Access, now func() time.Time) *Retrier {
	return &Retrier{store: store, access: access, now: now}
}

// Retry either requeues the same operation or returns the original receipt for the same request.
func (r *Retrier) Retry(ctx context.Context, id, key string) (OperationView, error) {
	caller, err := identity.PrincipalFromContext(ctx)
	if err != nil {
		return OperationView{}, err
	}

	length := utf8.RuneCountInString(key)
	if length < 8 || length > 128 {
		return OperationView{}, apperror.Invalid(
			"Idempotency-Key", "request.invalid_idempotency_key", "key must be 8 to 128 characters",
		)
	}

	if r == nil || r.store == nil || r.access == nil {
		return OperationView{}, unavailable()
	}

	const maxSaveAttempts = 3
	for range maxSaveAttempts {
		view, attemptErr := r.retryOnce(ctx, caller, id, key)
		if !errors.Is(attemptErr, ErrRetryConflict) {
			return view, attemptErr
		}
	}

	return OperationView{}, apperror.New(
		apperror.KindConflict, "request.concurrent_update", "operation changed concurrently",
	)
}

func (r *Retrier) retryOnce(
	ctx context.Context,
	caller identity.Principal,
	id, key string,
) (OperationView, error) {
	old, found, err := r.store.FindOperation(ctx, id)
	if err != nil {
		return OperationView{}, err
	}

	if !found {
		return OperationView{}, apperror.NotFound("operation.not_found")
	}

	now := r.now().UTC()

	lender, err := authorizeOperation(ctx, r.access, caller, old.Borrower, now)
	if err != nil {
		return OperationView{}, err
	}

	if !lender && old.TargetType == "lending" {
		return OperationView{}, apperror.New(
			apperror.KindForbidden, "auth.owner_required", "owner role required",
		)
	}

	var view OperationView

	err = r.store.TransactRetry(ctx, func(tx RetryTx) error {
		current, exists, readErr := tx.ReadForRetry(ctx, id)
		if readErr != nil {
			return readErr
		}

		if !exists || current.View.Borrower != old.Borrower ||
			current.View.TargetType != old.TargetType {
			return apperror.NotFound("operation.not_found")
		}

		view, readErr = retryInTransaction(ctx, tx, caller.UserID, key, &current, now)

		return readErr
	})
	if err != nil {
		return OperationView{}, err
	}

	return view, nil
}

func retryInTransaction(
	ctx context.Context,
	tx RetryTx,
	actorID, key string,
	record *RetryRecord,
	now time.Time,
) (OperationView, error) {
	receipt, found, err := tx.FindRetryReceipt(ctx, actorID, key)
	if err != nil {
		return OperationView{}, err
	}

	if found {
		if receipt.Command != retryCommand || receipt.Operation.ID != record.View.ID {
			return OperationView{}, apperror.Invalid(
				"Idempotency-Key",
				"request.idempotency_mismatch",
				"key used for a different request",
			)
		}

		return receipt.Operation, nil
	}

	next := record.View

	transition, err := retryTransition(&next, now)
	if err != nil {
		return OperationView{}, err
	}

	lending, err := tx.LendingProgress(ctx, next.LendingID)
	if err != nil {
		return OperationView{}, err
	}

	index := transition.StepIndex

	allowed, err := lending.CanRunStep(next.Kind, next.Steps[index].Name, now)
	if err != nil {
		return OperationView{}, err
	}

	err = tx.UpdateRetry(ctx, RetryChange{
		OperationID: next.ID, ExpectedVersion: record.Version, Transition: transition,
		CancelBeforeRun: !allowed,
	})
	if err != nil {
		return OperationView{}, err
	}

	next.Steps = slices.Clone(next.Steps)
	next.Steps[index].Status = string(domain.Pending)
	next.Status = string(transition.Status)
	next.Failure = nil
	next.UpdatedAt = transition.UpdatedAt

	err = tx.AddRetryReceipt(
		ctx,
		actorID,
		key,
		&RetryReceipt{Command: retryCommand, Operation: next},
	)

	return next, err
}

func retryTransition(view *OperationView, now time.Time) (domain.RetryTransition, error) {
	steps := make([]domain.RetryStep, 0, len(view.Steps))
	for _, step := range view.Steps {
		steps = append(steps, domain.RetryStep{Name: step.Name, Status: domain.Status(step.Status)})
	}

	var stoppedStep string
	if view.Failure != nil {
		stoppedStep = view.Failure.Step
	}

	transition, err := domain.Status(view.Status).Retry(steps, stoppedStep, now)
	if errors.Is(err, domain.ErrNotRetryable) {
		return domain.RetryTransition{}, apperror.New(
			apperror.KindConflict, "operation.not_retryable", "operation is not retryable",
		)
	}

	return transition, err
}
