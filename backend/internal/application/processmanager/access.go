package processmanager

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/authorization"
)

// AuthorizeDetail checks the current profile and compares both parts of the saved borrower.
// The existing lending reader also uses it while the shared store is being connected.
func AuthorizeDetail(
	ctx context.Context,
	access Access,
	caller appactor.Principal,
	owner BorrowerData,
	now time.Time,
) error {
	_, err := authorizeOperation(ctx, access, caller, owner, now)

	return err
}

func authorizeOperation(
	ctx context.Context,
	access Access,
	caller appactor.Principal,
	owner BorrowerData,
	now time.Time,
) (bool, error) {
	if access == nil {
		return false, unavailable()
	}

	lender, err := access.IsLender(ctx, caller)
	if err != nil {
		return false, err
	}

	if lender {
		return true, nil
	}

	borrower, err := actingBorrower(
		ctx,
		access,
		caller.UserID,
		owner.ID,
		now,
		apperror.CodeOperationNotFound,
	)
	if err != nil {
		return false, err
	}

	if borrower != owner {
		return false, apperror.NotFound(apperror.CodeOperationNotFound)
	}

	return false, nil
}

func actingBorrower(
	ctx context.Context,
	access Access,
	userID, borrowerID string,
	now time.Time,
	notFound string,
) (BorrowerData, error) {
	ref, err := authorization.ActingBorrower(ctx, access, userID, borrowerID, now, notFound)
	if err != nil {
		return BorrowerData{}, err
	}

	return BorrowerData{Kind: ref.Kind(), ID: ref.ID()}, nil
}
