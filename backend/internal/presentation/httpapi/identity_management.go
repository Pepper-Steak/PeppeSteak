package httpapi

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// AdminListUsers forwards to the identity handler.
func (s Server) AdminListUsers(
	ctx context.Context,
	request openapi.AdminListUsersRequestObject,
) (openapi.AdminListUsersResponseObject, error) {
	return s.identity.AdminListUsers(ctx, request)
}

// AdminCreateUserInvitation forwards to the identity handler.
func (s Server) AdminCreateUserInvitation(
	ctx context.Context,
	request openapi.AdminCreateUserInvitationRequestObject,
) (openapi.AdminCreateUserInvitationResponseObject, error) {
	return s.identity.AdminCreateUserInvitation(ctx, request)
}

// AdminCreateUserInvitationForExistingUser forwards to the identity handler.
func (s Server) AdminCreateUserInvitationForExistingUser(
	ctx context.Context,
	request openapi.AdminCreateUserInvitationForExistingUserRequestObject,
) (openapi.AdminCreateUserInvitationForExistingUserResponseObject, error) {
	return s.identity.AdminCreateUserInvitationForExistingUser(ctx, request)
}

// AdminUnlinkExternalIdentity forwards to the identity handler.
func (s Server) AdminUnlinkExternalIdentity(
	ctx context.Context,
	request openapi.AdminUnlinkExternalIdentityRequestObject,
) (openapi.AdminUnlinkExternalIdentityResponseObject, error) {
	return s.identity.AdminUnlinkExternalIdentity(ctx, request)
}

// AcceptInvitation forwards to the identity handler.
func (s Server) AcceptInvitation(
	ctx context.Context,
	request openapi.AcceptInvitationRequestObject,
) (openapi.AcceptInvitationResponseObject, error) {
	return s.identity.AcceptInvitation(ctx, request)
}

// Logout forwards to the identity handler.
func (s Server) Logout(
	ctx context.Context,
	request openapi.LogoutRequestObject,
) (openapi.LogoutResponseObject, error) {
	return s.identity.Logout(ctx, request)
}
