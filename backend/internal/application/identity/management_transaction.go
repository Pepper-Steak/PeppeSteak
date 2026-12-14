package identity

import (
	"context"
	"errors"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/retry"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

type managementAuthorization int

const (
	managementAuthorizationNone managementAuthorization = iota
	managementAuthorizationOwner
)

// auditSubject は監査に残す呼び出し元と対象。作成した ID や受け入れた招待のように
// transaction の中で初めて分かる値は、callback が書き換えてから記録する。
type auditSubject struct {
	caller appactor.Principal
	target string
}

func (s *managementCore) transact(
	ctx context.Context,
	caller appactor.Principal,
	action, target string,
	authorization managementAuthorization,
	fn func(ManagementTransaction) error,
) error {
	return s.transactFor(
		ctx,
		&auditSubject{caller: caller, target: target},
		action,
		authorization,
		fn,
	)
}

// transactFor は subject の呼び出し元で認可し、callback の後の subject を監査に残す。
func (s *managementCore) transactFor(
	ctx context.Context,
	subject *auditSubject,
	action string,
	authorization managementAuthorization,
	fn func(ManagementTransaction) error,
) error {
	caller := subject.caller

	err := retry.Run(domain.ErrVersionConflict, func() error {
		return s.store.Transact(ctx, func(tx ManagementTransaction) error {
			if authorization == managementAuthorizationOwner {
				authErr := managementOwner(ctx, tx, caller)
				if authErr != nil {
					return authErr
				}
			}

			return fn(tx)
		})
	})

	err = managementError(err)
	s.recordManagement(ctx, subject.caller, action, subject.target, err)

	return err
}

func managementOwner(
	ctx context.Context,
	tx ManagementTransaction,
	caller appactor.Principal,
) error {
	user, err := findCallerUser(ctx, tx, caller)
	if err != nil {
		return err
	}

	return requireOwnerRole(user.Role())
}

// findCallerUser は呼び出し元の利用者を読む。ID がないか、利用者が消えていれば 401 にする。
func findCallerUser(
	ctx context.Context,
	tx ManagementTransaction,
	caller appactor.Principal,
) (domain.User, error) {
	if caller.UserID == "" {
		return domain.User{}, apperror.Unauthenticated()
	}

	user, err := tx.FindUser(ctx, domain.UserID(caller.UserID))
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, apperror.Unauthenticated()
	}

	if err != nil {
		return domain.User{}, err
	}

	return user, nil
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
	if ok, mapped := apperror.Convert(err, managementErrors); ok {
		return mapped
	}

	return organizationError(err)
}

//nolint:gochecknoglobals // immutable domain-to-API error lookup table
var managementErrors = []apperror.Mapping{
	{
		Target:  ErrSessionStoreUnavailable,
		Kind:    apperror.KindUnavailable,
		Code:    apperror.CodeNotImplemented,
		Field:   "",
		Message: "identity session management ports are not connected",
	},
	{
		Target:  domain.ErrUserNotFound,
		Kind:    apperror.KindNotFound,
		Code:    "user.not_found",
		Field:   "",
		Message: "",
	},
	{
		Target:  domain.ErrInvitationNotFound,
		Kind:    apperror.KindNotFound,
		Code:    "invitation.not_found",
		Field:   "",
		Message: "",
	},
	{
		Target:  domain.ErrExternalIdentityNotFound,
		Kind:    apperror.KindNotFound,
		Code:    "external_identity.not_found",
		Field:   "",
		Message: "",
	},
	{
		Target:  domain.ErrInvitationGone,
		Kind:    apperror.KindGone,
		Code:    "invitation.gone",
		Field:   "",
		Message: "invitation expired or consumed",
	},
	{
		Target:  domain.ErrExternalIdentityConflict,
		Kind:    apperror.KindConflict,
		Code:    "external_identity.already_linked",
		Field:   "",
		Message: "identity already linked",
	},
	apperror.ConcurrentUpdateMapping(domain.ErrVersionConflict),
	{
		Target:  domain.ErrInvalidUser,
		Kind:    apperror.KindInvalid,
		Code:    "user.invalid_name",
		Field:   "displayName",
		Message: "name must be 1 to 64 characters",
	},
}

func (s *managementCore) recordManagement(
	ctx context.Context,
	caller appactor.Principal,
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

	appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
		Action: action, Target: target, Result: result, Reason: reason,
	})
}
