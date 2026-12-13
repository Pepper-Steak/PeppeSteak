package publication

import (
	"context"
	"errors"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/idempotency"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/retry"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

const endpointNotFound = "endpoint.not_found"

// Delete accepts removal of one of the caller's published services.
func (s *Registrations) Delete(
	ctx context.Context,
	caller appactor.Principal,
	key, endpointID string,
) (processmanager.OperationView, error) {
	err := idempotency.ValidateKey(key)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if s.store == nil {
		return processmanager.OperationView{}, apperror.NotImplemented(
			"publication persistence is unavailable",
		)
	}

	var attempt registrationAttempt

	attempt.key, attempt.actor = key, caller.UserID

	return retry.OnConflict(ErrConcurrentUpdate, func() (processmanager.OperationView, error) {
		attempt.now = s.clock.Now().UTC()

		return s.deleteOnce(ctx, &attempt, endpointID)
	})
}

func (s *Registrations) deleteOnce(
	ctx context.Context,
	attempt *registrationAttempt,
	endpointID string,
) (processmanager.OperationView, error) {
	var owner processmanager.BorrowerData

	err := s.store.Transact(ctx, func(tx RegistrationTx) error {
		target, readErr := findRemovalTarget(ctx, tx, attempt, endpointID)
		owner = target.owner

		return readErr
	})
	if err != nil {
		return processmanager.OperationView{}, err
	}

	// Identity may use the same database. Check membership outside the write transaction.
	attempt.borrower, err = s.authorizeStoredBorrower(
		ctx,
		attempt.actor,
		owner,
		attempt.now,
		endpointNotFound,
	)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	var accepted processmanager.OperationView

	err = s.store.Transact(ctx, func(tx RegistrationTx) error {
		var acceptErr error

		accepted, acceptErr = acceptRemoval(ctx, tx, attempt, endpointID)

		return acceptErr
	})

	return accepted, err
}

type removalTarget struct {
	owner    processmanager.BorrowerData
	endpoint *RemovalEndpoint
	replay   *processmanager.OperationView
}

func findRemovalTarget(
	ctx context.Context,
	tx RegistrationTx,
	attempt *registrationAttempt,
	endpointID string,
) (removalTarget, error) {
	receipt, found, err := tx.FindReceipt(ctx, attempt.actor, attempt.key)
	if err != nil {
		return removalTarget{}, err
	}

	if found {
		err = processmanager.ValidateReplay(
			&receipt,
			removalRequestIdentity(endpointID),
			"key was used for a different request",
		)
		if err != nil {
			return removalTarget{}, err
		}

		return removalTarget{
			owner:    receipt.Operation.Borrower,
			endpoint: nil,
			replay:   &receipt.Operation,
		}, nil
	}

	record, err := tx.Endpoint(ctx, domain.EndpointID(endpointID))
	if err != nil {
		return removalTarget{}, err
	}

	if record.Endpoint.Snapshot().ID != domain.EndpointID(endpointID) {
		return removalTarget{}, apperror.NotFound(endpointNotFound)
	}

	return removalTarget{owner: borrowerView(record.Borrower), endpoint: &record, replay: nil}, nil
}

func acceptRemoval(
	ctx context.Context,
	tx RegistrationTx,
	attempt *registrationAttempt,
	endpointID string,
) (processmanager.OperationView, error) {
	target, err := findRemovalTarget(ctx, tx, attempt, endpointID)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if target.owner != borrowerView(attempt.borrower) {
		return processmanager.OperationView{}, apperror.NotFound(endpointNotFound)
	}

	if target.replay != nil {
		return *target.replay, nil
	}

	record := target.endpoint
	if record.Borrower != attempt.borrower {
		return processmanager.OperationView{}, apperror.NotFound(endpointNotFound)
	}

	lease, err := tx.LendingByID(ctx, record.LendingID)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if lease.ID != record.LendingID || lease.Borrower != record.Borrower {
		return processmanager.OperationView{}, apperror.NotFound(apperror.CodeLendingNotFound)
	}

	if !lending.CanAcceptWork(lease.Status, lease.ExpiresAt, attempt.now) {
		return processmanager.OperationView{}, conflict(
			apperror.CodeLendingInactive,
			"lending must be active and within its deadline",
		)
	}

	return scheduleRemoval(ctx, tx, attempt, record, endpointID)
}

func scheduleRemoval(
	ctx context.Context,
	tx RegistrationTx,
	attempt *registrationAttempt,
	record *RemovalEndpoint,
	endpointID string,
) (processmanager.OperationView, error) {
	claim, err := tx.Name(ctx, record.Endpoint.Snapshot().PublicName)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	err = claim.CheckRemoval(record.LendingID)
	if err != nil {
		return processmanager.OperationView{}, registrationError(err)
	}

	operationID := tx.NewID("operation")

	err = record.Endpoint.RequestRemoval(operationID)
	if errors.Is(err, domain.ErrEndpointBusy) {
		return processmanager.OperationView{}, conflict(
			"endpoint.state_conflict",
			"endpoint already has an active operation",
		)
	}

	if err != nil {
		return processmanager.OperationView{}, err
	}

	operation := pendingEndpointOperation(
		attempt, record.LendingID, endpointID, operationID, deleteEndpointKind,
		"remove_route", "delete_dns_record", "revoke_port",
	)

	err = tx.ScheduleRemoval(ctx, &EndpointRemoval{Endpoint: record.Endpoint})
	if err != nil {
		return processmanager.OperationView{}, err
	}

	receipt := processmanager.Receipt{
		ActorID: attempt.actor, Key: attempt.key,
		Request: removalRequestIdentity(endpointID), Operation: operation,
	}
	err = tx.AddReceipt(ctx, &receipt)

	return operation, err
}

func removalRequestIdentity(endpointID string) processmanager.RequestIdentity {
	return processmanager.NewRequestIdentity("publication", deleteEndpointKind, endpointID)
}
