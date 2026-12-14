package identity

import (
	"context"
	"errors"
	"fmt"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// Access は他のコンテキストに、貸し手か（authorization.Lenders）、どの借り手として操作できるか
// （authorization.Borrowers）、借り手が登録済みか（lending の VerifyBorrower）を答える。
// セッションの役割は信用せず、呼ぶたびに保存された利用者と組織を読み直す。外部の IdP には問い合わせない。
type Access struct {
	users         domain.Repository
	organizations domain.OrganizationReader
}

// NewAccess は利用者と組織の読み取り先を受け取る。
func NewAccess(users domain.Repository, organizations domain.OrganizationReader) *Access {
	return &Access{users: users, organizations: organizations}
}

// IsLender は保存された役割で、呼び出し元が貸し手かを返す。
// 利用者がいなければ apperror.Unauthenticated を返す。
func (a *Access) IsLender(ctx context.Context, caller appactor.Principal) (bool, error) {
	if caller.UserID == "" {
		return false, apperror.Unauthenticated()
	}

	user, err := a.users.FindByID(ctx, domain.UserID(caller.UserID))
	if errors.Is(err, domain.ErrUserNotFound) {
		return false, apperror.Unauthenticated()
	}

	if err != nil {
		return false, fmt.Errorf("find caller: %w", err)
	}

	return user.Role() == domain.RoleOwner, nil
}

// VerifyBorrower は登録済みの個人か承認済みの組織であることを確かめる（D-79）。
func (a *Access) VerifyBorrower(
	ctx context.Context,
	borrower appactor.BorrowerReference,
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

// ActingBorrower は本人の個人の借り手か、now 時点で所属が有効な承認済みの組織を返す（D-78、D-80）。
// それ以外は apperror.NotFound。
func (a *Access) ActingBorrower(
	ctx context.Context,
	userID, borrowerID string,
	now time.Time,
) (appactor.BorrowerReference, error) {
	if userID == "" || borrowerID == "" {
		return appactor.BorrowerReference{}, apperror.NotFound(apperror.CodeBorrowerNotFound)
	}

	if borrowerID == userID {
		return appactor.BorrowerReference{UserID: userID, OrganizationID: ""}, nil
	}

	organization, err := a.findOrganization(ctx, borrowerID)
	if err != nil {
		return appactor.BorrowerReference{}, err
	}

	if !organization.Approved() || !organization.IsActiveMember(domain.UserID(userID), now) {
		return appactor.BorrowerReference{}, apperror.NotFound(apperror.CodeBorrowerNotFound)
	}

	return appactor.BorrowerReference{UserID: "", OrganizationID: borrowerID}, nil
}

func (a *Access) findOrganization(ctx context.Context, id string) (domain.Organization, error) {
	organization, err := a.organizations.FindOrganization(ctx, domain.OrganizationID(id))
	if errors.Is(err, domain.ErrOrganizationNotFound) {
		return domain.Organization{}, apperror.NotFound(apperror.CodeBorrowerNotFound)
	}

	if err != nil {
		return domain.Organization{}, fmt.Errorf("find lending organization: %w", err)
	}

	return organization, nil
}
