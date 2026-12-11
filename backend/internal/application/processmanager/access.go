package processmanager

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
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

	profile, err := access.GetMe(ctx, caller)
	if err != nil {
		return false, err
	}

	if profile.ID != caller.UserID || caller.UserID == "" {
		return false, apperror.Unauthenticated()
	}

	if profile.Role == "owner" {
		return true, nil
	}

	borrower, err := actingBorrower(
		ctx,
		access,
		caller.UserID,
		owner.ID,
		now,
		"operation.not_found",
	)
	if err != nil {
		return false, err
	}

	if borrower != owner {
		return false, apperror.NotFound("operation.not_found")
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
	if borrowerID == "" {
		return BorrowerData{}, apperror.NotFound(notFound)
	}

	ref, err := access.ActingBorrower(ctx, userID, borrowerID, now)

	problem, ok := apperror.As(err)
	if ok && problem.Kind == apperror.KindNotFound {
		return BorrowerData{}, apperror.NotFound(notFound)
	}

	if err != nil {
		return BorrowerData{}, err
	}

	if borrowerID == userID && ref.UserID == userID && ref.OrganizationID == "" {
		return BorrowerData{Kind: appactor.BorrowerKindUser, ID: borrowerID}, nil
	}

	if ref.OrganizationID == borrowerID && ref.UserID == "" {
		return BorrowerData{Kind: appactor.BorrowerKindOrganization, ID: borrowerID}, nil
	}

	return BorrowerData{}, apperror.NotFound(notFound)
}
