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
// Organization membership is not stored by the current identity infrastructure.
type LendingAccess struct {
	users domain.Repository
}

// NewLendingAccess creates the identity adapter consumed by lending use cases.
func NewLendingAccess(users domain.Repository) *LendingAccess {
	return &LendingAccess{users: users}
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

	return appidentity.NewMeView(&user), nil
}

// VerifyBorrower accepts a registered individual. Organization approval requires the
// organization and membership infrastructure that is tracked separately in Issue #10.
func (a *LendingAccess) VerifyBorrower(
	ctx context.Context,
	borrower appidentity.BorrowerReference,
) error {
	if borrower.UserID == "" || borrower.OrganizationID != "" {
		return apperror.NotFound("borrower.not_found")
	}

	_, err := a.users.FindByID(ctx, domain.UserID(borrower.UserID))
	if errors.Is(err, domain.ErrUserNotFound) {
		return apperror.NotFound("borrower.not_found")
	}

	if err != nil {
		return fmt.Errorf("find lending borrower: %w", err)
	}

	return nil
}

// ActingBorrower accepts only the caller as an individual borrower until identity
// membership storage is available.
func (*LendingAccess) ActingBorrower(
	_ context.Context,
	userID, borrowerID string,
	_ time.Time,
) (appidentity.BorrowerReference, error) {
	if userID == "" || borrowerID != userID {
		return appidentity.BorrowerReference{}, apperror.NotFound("borrower.not_found")
	}

	return appidentity.BorrowerReference{UserID: userID, OrganizationID: ""}, nil
}
