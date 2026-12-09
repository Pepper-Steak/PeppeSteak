package identity

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// ManagementService implements user administration and invitation acceptance.
type ManagementService struct {
	store               ManagementStore
	clock               Clock
	secrets             InvitationSecrets
	audit               AuditLogger
	githubUsers         GitHubUsers
	githubInstallations GitHubInstallations
}

// NewManagementService injects ports; no database or external SDK is required.
func NewManagementService(
	store ManagementStore,
	clock Clock,
	secrets InvitationSecrets,
	audit AuditLogger,
) *ManagementService {
	return &ManagementService{
		store:               store,
		clock:               clock,
		secrets:             secrets,
		audit:               audit,
		githubUsers:         nil,
		githubInstallations: nil,
	}
}

// ListUsers requires the current stored owner role.
func (s *ManagementService) ListUsers(ctx context.Context, caller Principal) ([]UserView, error) {
	views := make([]UserView, 0)
	err := s.transact(
		ctx,
		caller,
		"user.list",
		"users",
		"owner",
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
	caller Principal,
	name string,
) (UserView, InvitationView, error) {
	var (
		view   UserView
		invite InvitationView
	)

	err := s.transact(
		ctx,
		caller,
		"user.create",
		"users",
		"owner",
		func(tx ManagementTransaction) error {
			user, err := domain.NewUser(domain.UserID(s.secrets.NewID()), name, domain.RoleBorrower)
			if err != nil {
				return err
			}

			user = user.WithPersonalInvitation()

			err = tx.AddUser(ctx, user)
			if err != nil {
				return err
			}

			invite, err = s.issuePersonalInvitation(ctx, tx, user.ID())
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
	caller Principal,
	id string,
) (InvitationView, error) {
	var invite InvitationView

	err := s.transact(
		ctx,
		caller,
		"invitation.issue",
		id,
		"owner",
		func(tx ManagementTransaction) error {
			user, err := tx.FindUser(ctx, domain.UserID(id))
			if err != nil {
				return err
			}

			invite, err = s.issuePersonalInvitation(ctx, tx, user.ID())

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
	caller Principal,
	userID, linkID string,
) error {
	return s.transact(
		ctx,
		caller,
		"external_identity.unlink",
		userID,
		"owner",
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
		Principal{UserID: session.UserID, Role: ""},
		"auth.logout",
		"session",
		"",
		func(tx ManagementTransaction) error { return tx.RevokeSession(ctx, session.Reference) },
	)
}
