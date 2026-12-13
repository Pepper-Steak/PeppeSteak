package identity

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// ProfileReader reads the caller's current persisted identity and role.
type ProfileReader interface {
	GetMe(ctx context.Context, caller actor.Principal) (MeView, error)
}

// IsLender checks the caller's persisted role and rejects mismatched identities.
func IsLender(ctx context.Context, profiles ProfileReader, caller actor.Principal) (bool, error) {
	if profiles == nil {
		return false, apperror.Unauthenticated()
	}

	profile, err := profiles.GetMe(ctx, caller)
	if err != nil {
		return false, err
	}

	if caller.UserID == "" || profile.ID != caller.UserID {
		return false, apperror.Unauthenticated()
	}

	return domain.Role(profile.Role) == domain.RoleOwner, nil
}

// RequireLender enforces the persisted lender role and records the established denial audit.
func RequireLender(
	ctx context.Context,
	profiles ProfileReader,
	current clock.Clock,
	logger audit.Logger,
	caller actor.Principal,
	target string,
) error {
	lender, err := IsLender(ctx, profiles, caller)
	if err != nil {
		return err
	}

	if lender {
		return nil
	}

	audit.RecordRequestDecision(ctx, logger, current, caller, audit.Decision{
		Action: "authorization.denied",
		Target: target,
		Result: outcome.Denied(),
		Reason: apperror.CodeAuthOwnerRequired,
	})

	return apperror.New(
		apperror.KindForbidden,
		apperror.CodeAuthOwnerRequired,
		"owner role required",
	)
}
