package httpapi

import (
	"context"
	"net/http"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// authenticateSession puts the verified session and its caller into the context. The caller is
// empty until the session is linked to a user by accepting an invitation.
func authenticateSession(
	ctx context.Context,
	authenticator identity.SessionAuthenticator,
	token string,
) (context.Context, error) {
	session, err := authenticator.Authenticate(ctx, token)
	if err != nil {
		return nil, err
	}

	if session.Reference == "" {
		return nil, apperror.Unauthenticated()
	}

	ctx = identity.WithAuthenticatedSession(ctx, session)

	return appactor.WithPrincipal(ctx, appactor.Principal{UserID: session.UserID, Role: ""}), nil
}

// requireLinkedUser answers 401 to a session without a user, except for the operations that
// link the session to a user or end it.
func requireLinkedUser(
	next openapi.StrictHandlerFunc,
	operationID string,
) openapi.StrictHandlerFunc {
	switch operationID {
	case "AcceptInvitation", "Logout":
		return next
	default:
		return func(
			ctx context.Context,
			response http.ResponseWriter,
			request *http.Request,
			body any,
		) (any, error) {
			_, err := appactor.PrincipalFromContext(ctx)
			if err != nil {
				return nil, err
			}

			return next(ctx, response, request, body)
		}
	}
}
