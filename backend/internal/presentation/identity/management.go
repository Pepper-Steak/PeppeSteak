package identity

import (
	"context"
	"net/http"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// NewHandlerWithManagement connects the optional management ports at the composition root.
func NewHandlerWithManagement(service *app.Service, management *app.ManagementService) *Handler {
	return &Handler{service: service, management: management, sessionManagement: true}
}

// NewHandlerWithUserManagement connects user administration without session operations.
func NewHandlerWithUserManagement(
	service *app.Service,
	management *app.ManagementService,
) *Handler {
	return &Handler{service: service, management: management, sessionManagement: false}
}

// AdminListUsers converts the HTTP contract to its application use case.
func (h *Handler) AdminListUsers(
	ctx context.Context,
	_ openapi.AdminListUsersRequestObject,
) (openapi.AdminListUsersResponseObject, error) {
	caller, err := h.managementCaller(ctx)
	if err != nil {
		return nil, err
	}

	views, err := h.management.ListUsers(ctx, caller)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.User, 0, len(views))
	for _, view := range views {
		items = append(items, toUser(view))
	}

	return openapi.AdminListUsers200JSONResponse{Items: items}, nil
}

// AdminCreateUserInvitation converts the HTTP contract to its application use case.
func (h *Handler) AdminCreateUserInvitation(
	ctx context.Context,
	request openapi.AdminCreateUserInvitationRequestObject,
) (openapi.AdminCreateUserInvitationResponseObject, error) {
	caller, err := h.managementCaller(ctx)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, apperror.Invalid("body", "request.body_required", "body required")
	}

	user, invitation, err := h.management.CreateUser(ctx, caller, request.Body.DisplayName)
	if err != nil {
		return nil, err
	}

	return openapi.AdminCreateUserInvitation201JSONResponse{
		User:       toUser(user),
		Invitation: toInvitation(invitation),
	}, nil
}

// AdminCreateUserInvitationForExistingUser converts the HTTP contract to its application use case.
func (h *Handler) AdminCreateUserInvitationForExistingUser(
	ctx context.Context,
	request openapi.AdminCreateUserInvitationForExistingUserRequestObject,
) (openapi.AdminCreateUserInvitationForExistingUserResponseObject, error) {
	caller, err := h.managementCaller(ctx)
	if err != nil {
		return nil, err
	}

	invitation, err := h.management.InviteUser(ctx, caller, request.UserId)
	if err != nil {
		return nil, err
	}

	return openapi.AdminCreateUserInvitationForExistingUser201JSONResponse(
		toInvitation(invitation),
	), nil
}

// AdminUnlinkExternalIdentity converts the HTTP contract to its application use case.
func (h *Handler) AdminUnlinkExternalIdentity(
	ctx context.Context,
	request openapi.AdminUnlinkExternalIdentityRequestObject,
) (openapi.AdminUnlinkExternalIdentityResponseObject, error) {
	caller, err := h.managementCaller(ctx)
	if err != nil {
		return nil, err
	}

	err = h.requireSessionManagement()
	if err != nil {
		return nil, err
	}

	err = h.management.UnlinkExternalIdentity(
		ctx,
		caller,
		request.UserId,
		request.ExternalIdentityId,
	)
	if err != nil {
		return nil, err
	}

	return openapi.AdminUnlinkExternalIdentity204Response{}, nil
}

// AcceptInvitation converts the HTTP contract to its application use case.
func (h *Handler) AcceptInvitation(
	ctx context.Context,
	request openapi.AcceptInvitationRequestObject,
) (openapi.AcceptInvitationResponseObject, error) {
	err := h.requireSessionManagement()
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, apperror.Invalid("body", "request.body_required", "body required")
	}

	err = h.management.AcceptInvitation(ctx, request.Body.Token)
	if err != nil {
		return nil, err
	}

	return openapi.AcceptInvitation204Response{}, nil
}

// Logout converts the HTTP contract to its application use case.
func (h *Handler) Logout(
	ctx context.Context,
	_ openapi.LogoutRequestObject,
) (openapi.LogoutResponseObject, error) {
	err := h.requireSessionManagement()
	if err != nil {
		return nil, err
	}

	err = h.management.Logout(ctx)
	if err != nil {
		return nil, err
	}

	return logoutResponse{}, nil
}

func (h *Handler) managementCaller(ctx context.Context) (app.Principal, error) {
	caller, err := app.PrincipalFromContext(ctx)
	if err != nil {
		return app.Principal{}, err
	}

	return caller, h.requireManagement()
}

func (h *Handler) requireManagement() error {
	if h.management == nil {
		return apperror.New(
			apperror.KindUnavailable,
			"identity.not_connected",
			"identity management ports are not connected",
		)
	}

	return nil
}

func (h *Handler) requireSessionManagement() error {
	if h.sessionManagement {
		return h.requireManagement()
	}

	return apperror.New(
		apperror.KindUnavailable,
		"identity.not_connected",
		"identity session management ports are not connected",
	)
}

func toUser(view app.UserView) openapi.User {
	links := make([]openapi.ExternalIdentity, 0, len(view.ExternalIdentities))
	for _, link := range view.ExternalIdentities {
		links = append(
			links,
			openapi.ExternalIdentity{
				Id:          link.ID,
				Issuer:      link.Issuer,
				DisplayName: link.DisplayName,
				LinkedAt:    link.LinkedAt,
			},
		)
	}

	return openapi.User{
		Id:                 view.ID,
		DisplayName:        view.DisplayName,
		Role:               openapi.Role(view.Role),
		ExternalIdentities: links,
	}
}

func toInvitation(view app.InvitationView) openapi.InvitationLink {
	return openapi.InvitationLink{Token: view.Token, ExpiresAt: view.ExpiresAt}
}

type logoutResponse struct{}

func (logoutResponse) VisitLogoutResponse(w http.ResponseWriter) error {
	http.SetCookie(
		w,
		&http.Cookie{
			Name:     "__Host-session",
			Value:    "",
			Path:     "/",
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
			Expires:  time.Unix(1, 0),
		},
	)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)

	return nil
}
