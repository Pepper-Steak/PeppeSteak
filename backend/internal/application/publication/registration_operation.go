package publication

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
)

const (
	createEndpointKind = "create_endpoint"
	deleteEndpointKind = "delete_endpoint"
	operationPending   = "pending"
)

func registrationOperation(
	attempt *registrationAttempt,
	lendingID, endpointID, operationID string,
) processmanager.OperationView {
	return pendingEndpointOperation(
		attempt, lendingID, endpointID, operationID, createEndpointKind,
		"allow_port", "create_dns_record", "apply_route", "await_certificate",
	)
}

func pendingEndpointOperation(
	attempt *registrationAttempt,
	lendingID, endpointID, operationID, kind string,
	names ...string,
) processmanager.OperationView {
	steps := make([]processmanager.OperationStepView, 0, len(names))
	for _, name := range names {
		steps = append(
			steps,
			processmanager.OperationStepView{Name: name, Status: operationPending},
		)
	}

	return processmanager.OperationView{
		ID: operationID, Kind: kind, TargetType: "endpoint", TargetID: endpointID,
		Borrower: borrowerView(attempt.borrower), LendingID: lendingID, RequestedBy: attempt.actor,
		Status: operationPending, Steps: steps, Failure: nil,
		CreatedAt: attempt.now, UpdatedAt: attempt.now,
	}
}

func replay(
	receipt *processmanager.Receipt,
	borrower appactor.BorrowerReference,
	request processmanager.RequestIdentity,
) (processmanager.OperationView, error) {
	err := processmanager.ValidateReplay(
		receipt,
		request,
		"key was used for a different request",
	)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if receipt.Operation.Borrower != borrowerView(borrower) {
		return processmanager.OperationView{}, apperror.NotFound("operation.not_found")
	}

	return receipt.Operation, nil
}

// FindOperation returns an authorized publication operation. A missing operation allows
// the shared lookup to try a different context's reader.
func (s *Registrations) FindOperation(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) (processmanager.OperationView, bool, error) {
	var view processmanager.OperationView
	if s == nil || s.store == nil {
		return view, false, nil
	}

	var found bool

	var err error

	err = s.store.Transact(ctx, func(tx RegistrationTx) error {
		var readErr error

		view, found, readErr = tx.FindOperation(ctx, id)

		return readErr
	})
	if err != nil || !found {
		return view, false, err
	}

	err = s.authorizeOperation(ctx, caller, view.Borrower)

	return view, true, err
}

func (s *Registrations) authorizeOperation(
	ctx context.Context,
	caller appactor.Principal,
	owner processmanager.BorrowerData,
) error {
	lender, err := identity.IsLender(ctx, s.access, caller)
	if err != nil || lender {
		return err
	}

	_, err = s.authorizeStoredBorrower(
		ctx,
		caller.UserID,
		owner,
		s.clock.Now(),
		"operation.not_found",
	)

	return err
}

func (s *Registrations) authorizeStoredBorrower(
	ctx context.Context,
	userID string,
	owner processmanager.BorrowerData,
	now time.Time,
	notFoundCode string,
) (appactor.BorrowerReference, error) {
	borrower, err := s.actingBorrower(ctx, userID, owner.ID, now)

	problem, notFound := apperror.As(err)
	if notFound && problem.Kind == apperror.KindNotFound {
		return appactor.BorrowerReference{}, apperror.NotFound(notFoundCode)
	}

	if err != nil {
		return appactor.BorrowerReference{}, err
	}

	if borrowerView(borrower) != owner {
		return appactor.BorrowerReference{}, apperror.NotFound(notFoundCode)
	}

	return borrower, nil
}

func (s *Registrations) actingBorrower(
	ctx context.Context,
	userID, borrowerID string,
	now time.Time,
) (appactor.BorrowerReference, error) {
	if borrowerID == "" {
		return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
	}

	borrower, err := s.access.ActingBorrower(ctx, userID, borrowerID, now)
	if err != nil {
		return appactor.BorrowerReference{}, err
	}

	if (borrower.UserID == borrowerID && borrower.OrganizationID == "") ||
		(borrower.OrganizationID == borrowerID && borrower.UserID == "") {
		return borrower, nil
	}

	return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
}

func borrowerView(borrower appactor.BorrowerReference) processmanager.BorrowerData {
	if borrower.OrganizationID != "" {
		return processmanager.BorrowerData{
			Kind: appactor.BorrowerKindOrganization,
			ID:   borrower.OrganizationID,
		}
	}

	return processmanager.BorrowerData{Kind: appactor.BorrowerKindUser, ID: borrower.UserID}
}
