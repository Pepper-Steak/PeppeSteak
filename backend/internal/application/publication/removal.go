package publication

import (
	"context"
	"errors"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

const endpointNotFound = "endpoint.not_found"

// Delete accepts removal of one of the caller's published services.
func (s *Registrations) Delete(
	ctx context.Context,
	key, endpointID string,
) (lending.OperationView, error) {
	caller, err := identity.PrincipalFromContext(ctx)
	if err != nil {
		return lending.OperationView{}, err
	}

	err = lending.ValidateIdempotencyKey(key)
	if err != nil {
		return lending.OperationView{}, err
	}

	if s.store == nil {
		return lending.OperationView{}, unavailable(
			"api.not_implemented",
			"publication persistence is unavailable",
		)
	}

	var attempt registrationAttempt

	attempt.key, attempt.actor, attempt.now = key, caller.UserID, s.now().UTC()
	for range maxPublicationAttempts {
		accepted, err := s.deleteOnce(ctx, &attempt, endpointID)
		if !errors.Is(err, ErrConcurrentUpdate) {
			return accepted, err
		}

		attempt.now = s.now().UTC()
	}

	return lending.OperationView{}, concurrentUpdate()
}

func (s *Registrations) deleteOnce(
	ctx context.Context,
	attempt *registrationAttempt,
	endpointID string,
) (lending.OperationView, error) {
	var owner lending.BorrowerData

	err := s.store.Transact(ctx, func(tx RegistrationTx) error {
		target, readErr := findRemovalTarget(ctx, tx, attempt, endpointID)
		owner = target.owner

		return readErr
	})
	if err != nil {
		return lending.OperationView{}, err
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
		return lending.OperationView{}, err
	}

	var accepted lending.OperationView

	err = s.store.Transact(ctx, func(tx RegistrationTx) error {
		var acceptErr error

		accepted, acceptErr = acceptRemoval(ctx, tx, attempt, endpointID)

		return acceptErr
	})

	return accepted, err
}

type removalTarget struct {
	owner    lending.BorrowerData
	endpoint *RemovalEndpoint
	replay   *lending.OperationView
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
		if receipt.Operation.Kind != deleteEndpointKind ||
			receipt.Operation.TargetID != endpointID {
			return removalTarget{}, idempotencyMismatch()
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
) (lending.OperationView, error) {
	target, err := findRemovalTarget(ctx, tx, attempt, endpointID)
	if err != nil {
		return lending.OperationView{}, err
	}

	if target.owner != borrowerView(attempt.borrower) {
		return lending.OperationView{}, apperror.NotFound(endpointNotFound)
	}

	if target.replay != nil {
		return *target.replay, nil
	}

	record := target.endpoint
	if record.Borrower != attempt.borrower {
		return lending.OperationView{}, apperror.NotFound(endpointNotFound)
	}

	lease, err := tx.LendingByID(ctx, record.LendingID)
	if err != nil {
		return lending.OperationView{}, err
	}

	if lease.ID != record.LendingID || lease.Borrower != record.Borrower {
		return lending.OperationView{}, apperror.NotFound("lending.not_found")
	}

	if !lending.CanAcceptWork(lease.Status, lease.ExpiresAt, attempt.now) {
		return lending.OperationView{}, conflict(
			"lending.inactive",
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
) (lending.OperationView, error) {
	claim, err := tx.Name(ctx, record.Endpoint.Snapshot().PublicName)
	if err != nil {
		return lending.OperationView{}, err
	}

	err = claim.CheckRemoval(record.LendingID)
	if err != nil {
		return lending.OperationView{}, registrationError(err)
	}

	operationID := tx.NewID("operation")

	err = record.Endpoint.RequestRemoval(operationID)
	if errors.Is(err, domain.ErrEndpointBusy) {
		return lending.OperationView{}, conflict(
			"endpoint.state_conflict",
			"endpoint already has an active operation",
		)
	}

	if err != nil {
		return lending.OperationView{}, err
	}

	operation := pendingEndpointOperation(
		attempt, record.LendingID, endpointID, operationID, deleteEndpointKind,
		"remove_route", "delete_dns_record", "revoke_port",
	)

	var noBody CreateEndpointCommand

	err = tx.ScheduleRemoval(ctx, &EndpointRemoval{
		Key:      attempt.key,
		Receipt:  RegistrationReceipt{Command: noBody, Operation: operation},
		Endpoint: record.Endpoint,
	})

	return operation, err
}
