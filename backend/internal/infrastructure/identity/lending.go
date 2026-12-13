package identity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// LendingAccess implements the identity contract exposed to lending.
// Users and organizations are reread on every call; no external IdP is contacted.
type LendingAccess struct {
	users         domain.Repository
	organizations domain.OrganizationReader
	clock         appidentity.Clock
}

// NewLendingAccess creates the identity adapter consumed by lending use cases.
func NewLendingAccess(
	users domain.Repository,
	organizations domain.OrganizationReader,
	clock appidentity.Clock,
) *LendingAccess {
	return &LendingAccess{users: users, organizations: organizations, clock: clock}
}

// GetMe returns the current persisted profile and does not trust the session role.
func (a *LendingAccess) GetMe(
	ctx context.Context,
	caller appidentity.Principal,
) (appidentity.MeView, error) {
	user, err := a.users.FindByID(ctx, domain.UserID(caller.UserID))
	if errors.Is(err, domain.ErrUserNotFound) {
		return appidentity.MeView{}, apperror.Unauthenticated()
	}

	if err != nil {
		return appidentity.MeView{}, fmt.Errorf("find lending caller: %w", err)
	}

	organizations, err := a.organizations.ListOrganizationsForUser(ctx, user.ID())
	if err != nil {
		return appidentity.MeView{}, fmt.Errorf("list organizations: %w", err)
	}

	return appidentity.NewMeView(&user, organizations, a.clock.Now()), nil
}

// IsLender satisfies authorization.Lenders with the current persisted role.
func (a *LendingAccess) IsLender(ctx context.Context, caller appidentity.Principal) (bool, error) {
	profile, err := a.GetMe(ctx, caller)
	if err != nil {
		return false, err
	}

	return appidentity.ProfileIsLender(&profile, caller)
}

// VerifyBorrower accepts a registered individual or an approved organization (D-79).
func (a *LendingAccess) VerifyBorrower(
	ctx context.Context,
	borrower appidentity.BorrowerReference,
) error {
	switch {
	case borrower.UserID != "" && borrower.OrganizationID == "":
		_, err := a.users.FindByID(ctx, domain.UserID(borrower.UserID))
		if errors.Is(err, domain.ErrUserNotFound) {
			return apperror.NotFound(apperror.CodeBorrowerNotFound)
		}

		if err != nil {
			return fmt.Errorf("find lending borrower: %w", err)
		}

		return nil
	case borrower.UserID == "" && borrower.OrganizationID != "":
		organization, err := a.findOrganization(ctx, borrower.OrganizationID)
		if err != nil {
			return err
		}

		if !organization.Approved() {
			return apperror.NotFound(apperror.CodeBorrowerNotFound)
		}

		return nil
	default:
		return apperror.NotFound(apperror.CodeBorrowerNotFound)
	}
}

// ActingBorrower accepts the caller as an individual, or an approved organization in which
// the caller's membership is active at now (D-78, D-80).
func (a *LendingAccess) ActingBorrower(
	ctx context.Context,
	userID, borrowerID string,
	now time.Time,
) (appidentity.BorrowerReference, error) {
	if userID == "" || borrowerID == "" {
		return appidentity.BorrowerReference{}, apperror.NotFound(apperror.CodeBorrowerNotFound)
	}

	if borrowerID == userID {
		return appidentity.BorrowerReference{UserID: userID, OrganizationID: ""}, nil
	}

	organization, err := a.findOrganization(ctx, borrowerID)
	if err != nil {
		return appidentity.BorrowerReference{}, err
	}

	if !organization.Approved() || !organization.IsActiveMember(domain.UserID(userID), now) {
		return appidentity.BorrowerReference{}, apperror.NotFound(apperror.CodeBorrowerNotFound)
	}

	return appidentity.BorrowerReference{UserID: "", OrganizationID: borrowerID}, nil
}

func (a *LendingAccess) findOrganization(
	ctx context.Context,
	id string,
) (domain.Organization, error) {
	organization, err := a.organizations.FindOrganization(ctx, domain.OrganizationID(id))
	if errors.Is(err, domain.ErrOrganizationNotFound) {
		return domain.Organization{}, apperror.NotFound(apperror.CodeBorrowerNotFound)
	}

	if err != nil {
		return domain.Organization{}, fmt.Errorf("find lending organization: %w", err)
	}

	return organization, nil
}
