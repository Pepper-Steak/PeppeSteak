package identity

import (
	"context"
	"errors"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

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
	result, reason := outcome.FromError(err), ""
	if err != nil {
		reason = "identity.failed"

		problem, ok := apperror.As(err)
		if ok {
			reason = problem.Code
		}
	}

	RecordRequestDecision(ctx, s.audit, s.clock, caller, AuditDecision{
		Action: action, Target: target, Result: result, Reason: reason,
	})
}
