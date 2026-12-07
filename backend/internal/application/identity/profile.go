package identity

import (
	"context"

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
// Borrowers は本人を先頭に、所属が有効な組織を続ける。
type MeView struct {
	ID          string
	DisplayName string
	Role        string
	// CanCreateOrganization は招待制の組織を申請できる立場かを表す（D-79）。
	CanCreateOrganization bool
	Borrowers             []BorrowerView
}

// NewMeView は保存済みの利用者から MeView を作る。
// 組織と所属は identity に未実装のため、借り手は本人だけになり、組織は申請できない（Issue #10）。
func NewMeView(user *domain.User) MeView {
	return MeView{
		ID:                    string(user.ID()),
		DisplayName:           user.DisplayName(),
		Role:                  string(user.Role()),
		CanCreateOrganization: false,
		Borrowers: []BorrowerView{{
			Kind:              BorrowerKindUser,
			ID:                string(user.ID()),
			DisplayName:       user.DisplayName(),
			OrganizationAdmin: false,
		}},
	}
}

// GetMe は呼び出し元のプロフィールを返す。
func (s *Service) GetMe(ctx context.Context, caller Principal) (MeView, error) {
	user, err := s.loadCaller(ctx, caller)
	if err != nil {
		return MeView{}, err
	}

	return NewMeView(&user), nil
}
