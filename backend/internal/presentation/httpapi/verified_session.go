package httpapi

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
)

func authenticateSession(
	ctx context.Context,
	path string,
	authenticator identity.SessionAuthenticator,
	token string,
) (context.Context, error) {
	verifier, ok := authenticator.(identity.VerifiedSessionAuthenticator)
	if !ok {
		principal, err := authenticator.Authenticate(ctx, token)
		if err != nil {
			return nil, err
		}

		return identity.WithPrincipal(ctx, principal), nil
	}

	session, err := verifier.VerifySession(ctx, token)
	if err != nil {
		return nil, err
	}

	if session.Reference == "" {
		return nil, apperror.Unauthenticated()
	}

	if session.UserID == "" && path != "/api/v1/invitations/accept" &&
		path != "/api/v1/auth/logout" {
		return nil, apperror.Unauthenticated()
	}

	ctx = identity.WithAuthenticatedSession(ctx, session)

	return identity.WithPrincipal(ctx, identity.Principal{UserID: session.UserID, Role: ""}), nil
}
