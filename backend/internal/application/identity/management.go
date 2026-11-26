package identity

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

const minimumInvitationTokenRunes = 32

// ManagementService coordinates user administration without persistence or IdP dependencies.
type ManagementService struct {
	store   ManagementStore
	clock   Clock
	secrets InvitationSecrets
	audit   AuditLogger
}

// NewManagementService injects the transaction, time and secret-generation ports.
func NewManagementService(
	store ManagementStore,
	clock Clock,
	secrets InvitationSecrets,
	audit AuditLogger,
) *ManagementService {
	return &ManagementService{store: store, clock: clock, secrets: secrets, audit: audit}
}

func requireOwner(ctx context.Context, tx ManagementTransaction, caller Principal) error {
	if caller.UserID == "" {
		return apperror.Unauthenticated()
	}

	user, err := tx.FindUser(ctx, domain.UserID(caller.UserID))
	if errors.Is(err, domain.ErrUserNotFound) {
		return apperror.Unauthenticated()
	}

	if err != nil {
		return err
	}

	if user.Role() != domain.RoleOwner {
		return apperror.New(apperror.KindForbidden, "auth.owner_required", "owner required")
	}

	return nil
}

// ListUsers reads fresh authorization and user data in one snapshot.
func (s *ManagementService) ListUsers(ctx context.Context, caller Principal) ([]UserView, error) {
	views := make([]UserView, 0)
	err := s.transact(
		WithPrincipal(ctx, caller),
		"user.list",
		func(tx ManagementTransaction) error {
			err := requireOwner(ctx, tx, caller)
			if err != nil {
				return err
			}

			users, err := tx.ListUsers(ctx)
			if err != nil {
				return err
			}

			views = make([]UserView, 0, len(users))
			for _, user := range users {
				views = append(views, userView(user))
			}

			return nil
		},
	)

	return views, err
}

// CreateUser creates only borrowers and atomically issues their first invitation.
func (s *ManagementService) CreateUser(
	ctx context.Context,
	caller Principal,
	name string,
) (UserView, InvitationView, error) {
	var (
		view       UserView
		invitation InvitationView
	)

	err := s.transact(
		WithPrincipal(ctx, caller),
		"user.create",
		func(tx ManagementTransaction) error {
			err := requireOwner(ctx, tx, caller)
			if err != nil {
				return err
			}

			if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 64 ||
				strings.IndexFunc(name, unicode.IsControl) >= 0 {
				return apperror.Invalid(
					"displayName",
					"user.invalid_name",
					"name must be 1 to 64 characters",
				)
			}

			user, err := domain.NewUser(domain.UserID(s.secrets.NewID()), name, domain.RoleBorrower)
			if err != nil {
				return err
			}

			err = tx.AddUser(ctx, user)
			if err != nil {
				return err
			}

			invitation, err = s.issue(ctx, tx, user.ID())
			view = userView(user)

			return err
		},
	)

	return view, invitation, err
}

// InviteUser issues a token for an existing target without accepting a role from the request.
func (s *ManagementService) InviteUser(
	ctx context.Context,
	caller Principal,
	id string,
) (InvitationView, error) {
	var view InvitationView

	err := s.transact(
		WithPrincipal(ctx, caller),
		"invitation.issue",
		func(tx ManagementTransaction) error {
			err := requireOwner(ctx, tx, caller)
			if err != nil {
				return err
			}

			user, err := tx.FindUser(ctx, domain.UserID(id))
			if err != nil {
				return err
			}

			view, err = s.issue(ctx, tx, user.ID())

			return err
		},
	)

	return view, err
}

// AcceptInvitation consumes the token and links the verified identity atomically.
func (s *ManagementService) AcceptInvitation(ctx context.Context, token string) error {
	session, ok := AuthenticatedSessionFromContext(ctx)
	if !ok || session.Issuer == "" || session.Subject == "" {
		return apperror.Unauthenticated()
	}

	if utf8.RuneCountInString(token) < minimumInvitationTokenRunes {
		return apperror.NotFound("invitation.not_found")
	}

	return s.transact(ctx, "invitation.accept", func(tx ManagementTransaction) error {
		invitation, err := tx.FindInvitation(ctx, s.secrets.Digest(token))
		if err != nil {
			return err
		}

		invitation, err = invitation.Consume(s.clock.Now())
		if err != nil {
			return err
		}

		user, err := tx.FindUser(ctx, invitation.UserID())
		if err != nil {
			return err
		}

		link, err := domain.NewExternalIdentity(
			domain.ExternalIdentityID(s.secrets.NewID()),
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

		err = tx.SaveUser(ctx, user)
		if err != nil {
			return err
		}

		return tx.SaveInvitation(ctx, invitation)
	})
}

// UnlinkExternalIdentity revokes all of the target user's sessions in the same transaction.
func (s *ManagementService) UnlinkExternalIdentity(
	ctx context.Context,
	caller Principal,
	userID, linkID string,
) error {
	return s.transact(
		WithPrincipal(ctx, caller),
		"external_identity.unlink",
		func(tx ManagementTransaction) error {
			err := requireOwner(ctx, tx, caller)
			if err != nil {
				return err
			}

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

// Logout revokes the current verified session before the HTTP cookie is cleared.
func (s *ManagementService) Logout(ctx context.Context) error {
	session, ok := AuthenticatedSessionFromContext(ctx)
	if !ok {
		return apperror.Unauthenticated()
	}

	return s.transact(
		ctx,
		"auth.logout",
		func(tx ManagementTransaction) error { return tx.RevokeSession(ctx, session.Reference) },
	)
}

func userView(user domain.User) UserView {
	links := make([]ExternalIdentityView, 0, len(user.ExternalIdentities()))
	for _, link := range user.ExternalIdentities() {
		links = append(
			links,
			ExternalIdentityView{
				ID:          string(link.ID()),
				Issuer:      link.Issuer(),
				DisplayName: link.DisplayName(),
				LinkedAt:    link.LinkedAt(),
			},
		)
	}

	return UserView{
		ID:                 string(user.ID()),
		DisplayName:        user.DisplayName(),
		Role:               string(user.Role()),
		ExternalIdentities: links,
	}
}

func managementError(err error) error {
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		return apperror.NotFound("user.not_found")
	case errors.Is(err, domain.ErrInvitationNotFound):
		return apperror.NotFound("invitation.not_found")
	case errors.Is(err, domain.ErrExternalIdentityNotFound):
		return apperror.NotFound("external_identity.not_found")
	case errors.Is(err, domain.ErrInvitationGone):
		return apperror.New(apperror.KindGone, "invitation.gone", "invitation expired or consumed")
	case errors.Is(err, domain.ErrExternalIdentityConflict):
		return apperror.New(
			apperror.KindConflict,
			"external_identity.already_linked",
			"identity already linked",
		)
	default:
		return err
	}
}

func (s *ManagementService) transact(
	ctx context.Context,
	action string,
	change func(ManagementTransaction) error,
) error {
	for range maxSaveAttempts {
		err := s.store.Transact(ctx, change)
		if errors.Is(err, domain.ErrVersionConflict) {
			continue
		}

		s.record(ctx, action, err)

		return managementError(err)
	}

	return apperror.New(apperror.KindConflict, "request.concurrent_update", "try again")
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
