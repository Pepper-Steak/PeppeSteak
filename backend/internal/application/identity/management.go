package identity

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// ManagementService implements user administration and invitation acceptance.
type ManagementService struct {
	*managementCore

	invitations invitationSupport
}

// NewManagementService injects ports; no database or external SDK is required.
func NewManagementService(
	store ManagementStore,
	clock appclock.Clock,
	secrets InvitationSecrets,
	audit appaudit.Logger,
) *ManagementService {
	return &ManagementService{
		managementCore: newManagementCore(store, clock, audit),
		invitations:    invitationSupport{secrets: secrets},
	}
}

// ListUsers requires the current stored owner role.
func (s *ManagementService) ListUsers(
	ctx context.Context,
	caller appactor.Principal,
) ([]UserView, error) {
	views := make([]UserView, 0)
	err := s.transact(
		ctx,
		caller,
		"user.list",
		"users",
		managementAuthorizationOwner,
		func(tx ManagementTransaction) error {
			users, err := tx.ListUsers(ctx)
			if err != nil {
				return err
			}

			views = make([]UserView, 0, len(users))
			for _, user := range users {
				views = append(views, managementUserView(user))
			}

			return nil
		},
	)

	return views, err
}

// CreateUser registers only a borrower and atomically issues their first personal invitation.
func (s *ManagementService) CreateUser(
	ctx context.Context,
	caller appactor.Principal,
	name string,
) (UserView, InvitationView, error) {
	var (
		view   UserView
		invite InvitationView
	)

	subject := auditSubject{caller: caller, target: "users"}

	err := s.transactFor(
		ctx,
		&subject,
		"user.create",
		managementAuthorizationOwner,
		func(tx ManagementTransaction) error {
			user, err := domain.NewUser(
				domain.UserID(s.invitations.secrets.NewID()),
				name,
				domain.RoleBorrower,
			)
			if err != nil {
				return err
			}

			user = user.WithPersonalInvitation()
			subject.target = string(user.ID())

			err = tx.AddUser(ctx, user)
			if err != nil {
				return err
			}

			invite, err = s.invitations.issuePersonalInvitation(ctx, tx, s.clock.Now(), user.ID())
			view = managementUserView(user)

			return err
		},
	)
	if err != nil {
		return UserView{}, InvitationView{}, err
	}

	return view, invite, nil
}

// InviteUser issues a personal invitation for an existing user. Organization issuance belongs to organization APIs.
func (s *ManagementService) InviteUser(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) (InvitationView, error) {
	var invite InvitationView

	err := s.transact(
		ctx,
		caller,
		"invitation.issue",
		id,
		managementAuthorizationOwner,
		func(tx ManagementTransaction) error {
			user, err := tx.FindUser(ctx, domain.UserID(id))
			if err != nil {
				return err
			}

			invite, err = s.invitations.issuePersonalInvitation(ctx, tx, s.clock.Now(), user.ID())

			return err
		},
	)
	if err != nil {
		return InvitationView{}, err
	}

	return invite, nil
}

// UnlinkExternalIdentity removes a link and revokes all sessions for its owning user.
func (s *ManagementService) UnlinkExternalIdentity(
	ctx context.Context,
	caller appactor.Principal,
	userID, linkID string,
) error {
	return s.transact(
		ctx,
		caller,
		"external_identity.unlink",
		userID,
		managementAuthorizationOwner,
		func(tx ManagementTransaction) error {
			user, err := tx.FindUser(ctx, domain.UserID(userID))
			if err != nil {
				return err
			}

			err = user.UnlinkExternalIdentity(domain.ExternalIdentityID(linkID))
			if err != nil {
				return err
			}

			err = tx.SaveUser(ctx, user)
			if err != nil {
				return err
			}

			return tx.RevokeUserSessions(ctx, user.ID())
		},
	)
}

// Logout revokes only the current verified session.
func (s *ManagementService) Logout(ctx context.Context) error {
	session, ok := AuthenticatedSessionFromContext(ctx)
	if !ok {
		return apperror.Unauthenticated()
	}

	return s.transact(
		ctx,
		appactor.Principal{UserID: session.UserID, Role: ""},
		"auth.logout",
		"session",
		managementAuthorizationNone,
		func(tx ManagementTransaction) error { return tx.RevokeSession(ctx, session.Reference) },
	)
}
