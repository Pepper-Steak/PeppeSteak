package identity

import (
	"context"
	"unicode/utf8"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

const minimumInvitationTokenRunes = 32

// AcceptInvitation links the verified identity and joins an optional organization atomically with token consumption.
func (s *ManagementService) AcceptInvitation(ctx context.Context, token string) error {
	session, ok := AuthenticatedSessionFromContext(ctx)
	if !ok || session.Issuer == "" || session.Subject == "" {
		return apperror.Unauthenticated()
	}

	if utf8.RuneCountInString(token) < minimumInvitationTokenRunes {
		return apperror.NotFound("invitation.not_found")
	}

	return s.transact(
		ctx,
		Principal{UserID: session.UserID, Role: ""},
		"invitation.accept",
		"invitation",
		"",
		func(tx ManagementTransaction) error {
			invitation, err := tx.FindInvitation(ctx, s.secrets.Digest(token))
			if err != nil {
				return err
			}

			invitation, err = invitation.Consume(s.clock.Now())
			if err != nil {
				return err
			}

			err = s.linkInvitedUser(ctx, tx, invitation.UserID(), session)
			if err != nil {
				return err
			}

			err = joinInvitedOrganization(ctx, tx, invitation)
			if err != nil {
				return err
			}

			return tx.SaveInvitation(ctx, invitation)
		},
	)
}

func (s *ManagementService) issue(
	ctx context.Context,
	tx ManagementTransaction,
	id domain.UserID,
) (InvitationView, error) {
	token, err := s.secrets.NewToken()
	if err != nil {
		return InvitationView{}, err
	}

	invitation, err := domain.NewInvitation(
		domain.InvitationID(s.secrets.NewID()),
		id,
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

func (s *ManagementService) linkInvitedUser(
	ctx context.Context,
	tx ManagementTransaction,
	id domain.UserID,
	session AuthenticatedSession,
) error {
	user, err := tx.FindUser(ctx, id)
	if err != nil {
		return err
	}

	link, err := domain.NewExternalIdentity(domain.ExternalIdentityID(s.secrets.NewID()),
		session.Issuer, session.Subject, session.DisplayName, s.clock.Now())
	if err != nil {
		return err
	}

	err = user.LinkExternalIdentity(link)
	if err != nil {
		return err
	}

	return tx.SaveUser(ctx, user)
}

func joinInvitedOrganization(
	ctx context.Context,
	tx ManagementTransaction,
	invitation domain.Invitation,
) error {
	if invitation.OrganizationID() == "" {
		return nil
	}

	policy, err := tx.OrganizationAdmission(ctx, invitation.OrganizationID())
	if err != nil {
		return err
	}

	err = policy.CheckInvitation()
	if err != nil {
		return err
	}

	return tx.AddInvitedMember(ctx, invitation.OrganizationID(), invitation.UserID())
}
