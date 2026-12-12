package identity

import (
	"context"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// issuePersonalInvitation は個人招待を保存し、利用者に渡すトークンを返す。
func (s invitationSupport) issuePersonalInvitation(
	ctx context.Context,
	tx ManagementTransaction,
	now time.Time,
	userID domain.UserID,
) (InvitationView, error) {
	return s.issueInvitation(ctx, tx, now, userID, "")
}

// issueInvitation は招待を保存し、利用者に渡すトークンを返す。組織が空なら個人招待。
func (s invitationSupport) issueInvitation(
	ctx context.Context,
	tx ManagementTransaction,
	now time.Time,
	userID domain.UserID,
	organizationID domain.OrganizationID,
) (InvitationView, error) {
	token, err := s.secrets.NewToken()
	if err != nil {
		return InvitationView{}, err
	}

	invitation, err := domain.NewInvitation(
		domain.InvitationID(s.secrets.NewID()),
		userID,
		organizationID,
		s.secrets.Digest(token),
		now,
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
