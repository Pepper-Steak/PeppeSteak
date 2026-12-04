package identity

import (
	"context"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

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
