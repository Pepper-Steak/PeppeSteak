package identity

import (
	"context"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// BorrowerView は呼び出し元が借り手として操作できる対象を表す。
// Kind は BorrowerKindUser か BorrowerKindOrganization。
type BorrowerView struct {
	Kind        string
	ID          string
	DisplayName string
	// OrganizationAdmin は、組織の借り手で呼び出し元がその組織の管理者のときに true（D-82）。
	OrganizationAdmin bool
}

// MeView は Frontend に表示するログイン中の利用者を表す。
// Borrowers は本人を先頭に、所属が有効な承認済みの組織をその後に並べる。
type MeView struct {
	ID          string
	DisplayName string
	Role        string
	// CanCreateOrganization は招待制の組織を申請できる立場かを表す（D-79）。
	CanCreateOrganization bool
	Borrowers             []BorrowerView
}

// NewMeView は保存済みの利用者と組織から、now の時点の MeView を作る。
// 承認の前の組織は資源を使えないので、借り手に含めない（D-79）。
func NewMeView(user *domain.User, organizations []domain.Organization, now time.Time) MeView {
	canCreate := domain.CanCreateOrganization(user, organizations, now)
	borrowers := []BorrowerView{{
		Kind:              BorrowerKindUser,
		ID:                string(user.ID()),
		DisplayName:       user.DisplayName(),
		OrganizationAdmin: false,
	}}

	for index := range organizations {
		organization := &organizations[index]
		if !organization.Approved() || !organization.IsActiveMember(user.ID(), now) {
			continue
		}

		borrowers = append(borrowers, BorrowerView{
			Kind:              BorrowerKindOrganization,
			ID:                string(organization.ID()),
			DisplayName:       organization.Name(),
			OrganizationAdmin: canCreate && organization.HasActiveAdminRole(user.ID(), now),
		})
	}

	return MeView{
		ID:                    string(user.ID()),
		DisplayName:           user.DisplayName(),
		Role:                  string(user.Role()),
		CanCreateOrganization: canCreate,
		Borrowers:             borrowers,
	}
}

// WithOrganizations は所属の判定に使う組織の読み取りをつなぐ。
func (s *Service) WithOrganizations(organizations domain.OrganizationReader) *Service {
	s.organizations = organizations

	return s
}

// GetMe は呼び出し元のプロフィールを返す。
func (s *Service) GetMe(ctx context.Context, caller Principal) (MeView, error) {
	user, err := s.loadCaller(ctx, caller)
	if err != nil {
		return MeView{}, err
	}

	var organizations []domain.Organization

	if s.organizations != nil {
		organizations, err = s.organizations.ListOrganizationsForUser(ctx, user.ID())
		if err != nil {
			return MeView{}, err
		}
	}

	return NewMeView(&user, organizations, s.clock.Now()), nil
}

// RequireOwner checks the caller's current stored role for a lender-only query.
func (s *Service) RequireOwner(ctx context.Context, caller Principal) error {
	if caller.UserID == "" {
		return apperror.Unauthenticated()
	}

	user, err := s.loadCaller(ctx, caller)
	if err != nil {
		return err
	}

	return requireOwnerRole(user.Role())
}

func requireOwnerRole(role domain.Role) error {
	if role != domain.RoleOwner {
		return apperror.New(
			apperror.KindForbidden,
			apperror.CodeAuthOwnerRequired,
			"owner required",
		)
	}

	return nil
}
