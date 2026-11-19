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

	return appidentity.MeView{
		ID:          string(user.ID()),
		DisplayName: user.DisplayName(),
		Role:        string(user.Role()),
	}, nil
}

// ResolveBorrower accepts a registered individual. Organization resolution requires the
// organization and membership infrastructure that is tracked separately in Issue #10.
func (a *LendingAccess) ResolveBorrower(
	ctx context.Context,
	id string,
) (appidentity.BorrowerReference, error) {
	user, err := a.users.FindByID(ctx, domain.UserID(id))
	if errors.Is(err, domain.ErrUserNotFound) {
		return appidentity.BorrowerReference{}, apperror.NotFound("borrower.not_found")
	}

	if err != nil {
		return appidentity.BorrowerReference{}, fmt.Errorf("find lending borrower: %w", err)
	}

	return appidentity.BorrowerReference{UserID: string(user.ID()), OrganizationID: ""}, nil
}

// ActiveOrganizationIDs returns no memberships until identity membership storage is available.
func (*LendingAccess) ActiveOrganizationIDs(
	context.Context,
	string,
	time.Time,
) ([]string, error) {
	return []string{}, nil
}
