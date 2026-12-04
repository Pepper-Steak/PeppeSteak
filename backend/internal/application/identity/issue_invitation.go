package identity

import (
	"context"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// issuePersonalInvitation は個人招待を保存し、利用者に渡すトークンを返す。
func (s *ManagementService) issuePersonalInvitation(
	ctx context.Context,
	tx ManagementTransaction,
	userID domain.UserID,
) (InvitationView, error) {
	token, err := s.secrets.NewToken()
	if err != nil {
		return InvitationView{}, err
	}

	invitation, err := domain.NewInvitation(
		domain.InvitationID(s.secrets.NewID()),
		userID,
		"",
		s.secrets.Digest(token),
		s.clock.Now(),
	)
	if err != nil {
		return InvitationView{}, err
	}

	err = tx.SaveInvitation(ctx, invitation)
	if err != nil {
		return InvitationView{}, err
	}

	return InvitationView{Token: token, ExpiresAt: invitation.ExpiresAt()}, nil
}
