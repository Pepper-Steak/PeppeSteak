package publication

import (
	"context"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
)

const (
	createEndpointKind = "create_endpoint"
	operationPending   = "pending"
)

func registrationOperation(
	attempt *registrationAttempt,
	lendingID, endpointID, operationID string,
) lending.OperationView {
	return lending.OperationView{
		ID: operationID, Kind: createEndpointKind, TargetType: "endpoint", TargetID: endpointID,
		Borrower: borrowerView(attempt.borrower), LendingID: lendingID, RequestedBy: attempt.actor,
		Status:  operationPending,
		Failure: nil,
		Steps: []lending.OperationStepView{
			{Name: "allow_port", Status: operationPending},
			{Name: "create_dns_record", Status: operationPending},
			{Name: "apply_route", Status: operationPending},
			{Name: "await_certificate", Status: operationPending},
		},
		CreatedAt: attempt.now, UpdatedAt: attempt.now,
	}
}

func replay(
	receipt *RegistrationReceipt,
	borrower identity.BorrowerReference,
	command CreateEndpointCommand,
) (lending.OperationView, error) {
	if receipt.Operation.Kind != createEndpointKind || receipt.Command != command {
		return lending.OperationView{}, apperror.Invalid(
			"Idempotency-Key",
			"request.idempotency_mismatch",
			"key was used for a different request",
		)
	}

	if receipt.Operation.Borrower != borrowerView(borrower) {
		return lending.OperationView{}, apperror.NotFound("operation.not_found")
	}

	return receipt.Operation, nil
}

// FindOperation returns an authorized publication operation. A missing operation allows
// the HTTP router to try a different context's reader.
func (s *Registrations) FindOperation(
	ctx context.Context,
	id string,
) (lending.OperationView, bool, error) {
	var view lending.OperationView
	if s == nil || s.store == nil {
		return view, false, nil
	}

	caller, err := identity.PrincipalFromContext(ctx)
	if err != nil {
		return view, false, err
	}

	var found bool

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
	caller identity.Principal,
	owner lending.BorrowerData,
) error {
	profile, err := s.access.GetMe(ctx, caller)
	if err != nil || profile.Role == "owner" {
		return err
	}

	borrower, err := s.actingBorrower(ctx, caller.UserID, owner.ID, s.now())

	problem, notFound := apperror.As(err)
	if notFound && problem.Kind == apperror.KindNotFound {
		return apperror.NotFound("operation.not_found")
	}

	if err != nil {
		return err
	}

	if borrowerView(borrower) != owner {
		return apperror.NotFound("operation.not_found")
	}

	return nil
}

func (s *Registrations) actingBorrower(
	ctx context.Context,
	userID, borrowerID string,
	now time.Time,
) (identity.BorrowerReference, error) {
	if borrowerID == "" {
		return identity.BorrowerReference{}, apperror.NotFound("borrower.not_found")
	}

	borrower, err := s.access.ActingBorrower(ctx, userID, borrowerID, now)
	if err != nil {
		return identity.BorrowerReference{}, err
	}

	if (borrower.UserID == borrowerID && borrower.OrganizationID == "") ||
		(borrower.OrganizationID == borrowerID && borrower.UserID == "") {
		return borrower, nil
	}

	return identity.BorrowerReference{}, apperror.NotFound("borrower.not_found")
}

func borrowerView(borrower identity.BorrowerReference) lending.BorrowerData {
	if borrower.OrganizationID != "" {
		return lending.BorrowerData{
			Kind: identity.BorrowerKindOrganization,
			ID:   borrower.OrganizationID,
		}
	}

	return lending.BorrowerData{Kind: identity.BorrowerKindUser, ID: borrower.UserID}
}
