package httpapi

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// AdminListUsers forwards to the identity context.
func (s Server) AdminListUsers(
	ctx context.Context,
	request openapi.AdminListUsersRequestObject,
) (openapi.AdminListUsersResponseObject, error) {
	return s.handlers.Identity.AdminListUsers(ctx, request)
}

// AdminCreateUserInvitation forwards to the identity context.
func (s Server) AdminCreateUserInvitation(
	ctx context.Context,
	request openapi.AdminCreateUserInvitationRequestObject,
) (openapi.AdminCreateUserInvitationResponseObject, error) {
	return s.handlers.Identity.AdminCreateUserInvitation(ctx, request)
}

// AdminCreateUserInvitationForExistingUser forwards to the identity context.
func (s Server) AdminCreateUserInvitationForExistingUser(
	ctx context.Context,
	request openapi.AdminCreateUserInvitationForExistingUserRequestObject,
) (openapi.AdminCreateUserInvitationForExistingUserResponseObject, error) {
	return s.handlers.Identity.AdminCreateUserInvitationForExistingUser(ctx, request)
}

// AdminUnlinkExternalIdentity forwards to the identity context.
func (s Server) AdminUnlinkExternalIdentity(
	ctx context.Context,
	request openapi.AdminUnlinkExternalIdentityRequestObject,
) (openapi.AdminUnlinkExternalIdentityResponseObject, error) {
	return s.handlers.Identity.AdminUnlinkExternalIdentity(ctx, request)
}

// AcceptInvitation forwards to the identity context.
func (s Server) AcceptInvitation(
	ctx context.Context,
	request openapi.AcceptInvitationRequestObject,
) (openapi.AcceptInvitationResponseObject, error) {
	return s.handlers.Identity.AcceptInvitation(ctx, request)
}

// Logout forwards to the identity context.
func (s Server) Logout(
	ctx context.Context,
	request openapi.LogoutRequestObject,
) (openapi.LogoutResponseObject, error) {
	return s.handlers.Identity.Logout(ctx, request)
}
