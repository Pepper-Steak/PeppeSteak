package compute

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
)

// FindOperation returns found=false for IDs outside compute, allowing the existing lending reader to handle them.
func (s *Service) FindOperation(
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

	err = s.store.Transact(ctx, func(tx Tx) error {
		var readErr error

		view, found, readErr = tx.Operation(id)
		if readErr != nil || !found {
			return readErr
		}

		owner, readErr := tx.IsOwner(caller.UserID)
		if readErr != nil || owner {
			return readErr
		}

		scope, readErr := tx.Scope(view.Borrower.ID, s.now())
		if readErr != nil {
			return readErr
		}

		if scope.Borrower == view.Borrower && scope.permits(caller.UserID) {
			return nil
		}

		return apperror.NotFound("operation.not_found")
	})

	return view, found, err
}
