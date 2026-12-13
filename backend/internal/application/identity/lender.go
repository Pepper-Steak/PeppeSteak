package identity

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// IsLender は authorization.Lenders を満たす。保存された役割で、呼び出し元が貸し手かを返す。
func (s *Service) IsLender(ctx context.Context, caller actor.Principal) (bool, error) {
	profile, err := s.GetMe(ctx, caller)
	if err != nil {
		return false, err
	}

	return ProfileIsLender(&profile, caller)
}

// ProfileIsLender は読み込んだプロフィールが呼び出し元本人のもので、貸し手の役割を持つかを返す。
// 別の利用者のプロフィールには apperror.Unauthenticated を返す。
func ProfileIsLender(profile *MeView, caller actor.Principal) (bool, error) {
	if caller.UserID == "" || profile.ID != caller.UserID {
		return false, apperror.Unauthenticated()
	}

	return domain.Role(profile.Role) == domain.RoleOwner, nil
}
