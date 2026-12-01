package identity

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

const minimumInvitationTokenRunes = 32

// ManagementService implements user administration and invitation acceptance.
type ManagementService struct {
	store   ManagementStore
	clock   Clock
	secrets InvitationSecrets
	audit   AuditLogger
}

// NewManagementService injects ports; no database or external SDK is required.
func NewManagementService(
	store ManagementStore,
	clock Clock,
	secrets InvitationSecrets,
	audit AuditLogger,
) *ManagementService {
	return &ManagementService{store: store, clock: clock, secrets: secrets, audit: audit}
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

			err = tx.AddUser(ctx, user)
			if err != nil {
				return err
			}

			invite, err = s.issue(ctx, tx, user.ID())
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

			invite, err = s.issue(ctx, tx, user.ID())

			return err
		},
	)
	if err != nil {
		return InvitationView{}, err
	}

	return invite, nil
}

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

func (s *ManagementService) transact(
	ctx context.Context,
	caller Principal,
	action, target string,
	requiredRole string,
	fn func(ManagementTransaction) error,
) error {
	var err error
	for range maxSaveAttempts {
		err = s.store.Transact(ctx, func(tx ManagementTransaction) error {
			if requiredRole != "" {
				authErr := managementOwner(ctx, tx, caller)
				if authErr != nil {
					return authErr
				}
			}

			return fn(tx)
		})
		if !errors.Is(err, domain.ErrVersionConflict) {
			break
		}
	}

	err = managementError(err)
	s.recordManagement(ctx, caller, action, target, err)

	return err
}

func managementOwner(ctx context.Context, tx ManagementTransaction, caller Principal) error {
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

func managementUserView(user domain.User) UserView {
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
	case errors.Is(err, domain.ErrOrganizationUnavailable):
		return apperror.New(
			apperror.KindConflict,
			"organization.invitation_not_supported",
			"organization cannot accept invitation",
		)
	case errors.Is(err, domain.ErrExternalIdentityConflict):
		return apperror.New(
			apperror.KindConflict,
			"external_identity.already_linked",
			"identity already linked",
		)
	case errors.Is(err, domain.ErrVersionConflict):
		return apperror.New(apperror.KindConflict, "request.concurrent_update", "try again")
	case errors.Is(err, domain.ErrInvalidUser):
		return apperror.Invalid(
			"displayName",
			"user.invalid_name",
			"name must be 1 to 64 characters",
		)
	default:
		return err
	}
}

func (s *ManagementService) recordManagement(
	ctx context.Context,
	caller Principal,
	action, target string,
	err error,
) {
	if s.audit == nil {
		return
	}

	metadata := AuditMetadataFromContext(ctx)

	result, reason := "success", ""
	if err != nil {
		result = "error"
		reason = "identity.failed"

		problem, ok := apperror.As(err)
		if ok {
			reason = problem.Code
		}
	}

	event := AuditEvent{
		OccurredAt: s.clock.Now().UTC(),
		RequestID:  metadata.RequestID,
		ActorID:    caller.UserID,
		SourceIP:   metadata.SourceIP,
		Method:     metadata.Method,
		Action:     action,
		Target:     target,
		Result:     result,
		Reason:     reason,
	}
	s.audit.Record(ctx, &event)
}
