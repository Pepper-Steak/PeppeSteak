package identity

import (
	"context"
	"time"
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

	// 初めて受け入れるセッションには利用者がまだないため、招待を読めたら招待先の利用者として記録する。
	subject := auditSubject{
		caller: Principal{UserID: session.UserID, Role: ""},
		target: "invitation",
	}

	return s.transactFor(
		ctx,
		&subject,
		"invitation.accept",
		managementAuthorizationNone,
		func(tx ManagementTransaction) error {
			invitation, err := tx.FindInvitation(ctx, s.invitations.secrets.Digest(token))
			if err != nil {
				return err
			}

			subject.target = string(invitation.ID())
			if session.UserID == "" {
				subject.caller.UserID = string(invitation.UserID())
			}

			now := s.clock.Now()

			invitation, err = invitation.Consume(now)
			if err != nil {
				return err
			}

			err = s.linkInvitedUser(ctx, tx, invitation.UserID(), session)
			if err != nil {
				return err
			}

			err = joinInvitedOrganization(ctx, tx, invitation, now)
			if err != nil {
				return err
			}

			return tx.SaveInvitation(ctx, invitation)
		},
	)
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

	link, err := domain.NewExternalIdentity(
		domain.ExternalIdentityID(s.invitations.secrets.NewID()),
		session.Issuer,
		session.Subject,
		session.DisplayName,
		s.clock.Now(),
	)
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
	now time.Time,
) error {
	if invitation.OrganizationID() == "" {
		return nil
	}

	organization, err := tx.FindOrganization(ctx, invitation.OrganizationID())
	if err != nil {
		return err
	}

	eligible, err := eligibleOrganizationAdmins(ctx, tx, &organization, now)
	if err != nil {
		return err
	}

	err = organization.AdmitInvitedMember(invitation.UserID(), now, eligible)
	if err != nil {
		return err
	}

	return tx.SaveOrganization(ctx, &organization)
}
