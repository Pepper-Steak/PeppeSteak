// Package identity is the HTTP side of the identity context: it converts between
// generated API types and application DTOs and calls use cases. No business rules here.
package identity

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// Handler serves the identity operations of the OpenAPI contract.
type Handler struct {
	service           *appidentity.Service
	management        *appidentity.ManagementService
	sessionManagement bool
}

// NewHandler creates the handler.
func NewHandler(service *appidentity.Service) *Handler {
	return &Handler{service: service, management: nil, sessionManagement: false}
}

// GetMe returns the logged-in user.
func (h *Handler) GetMe(
	ctx context.Context,
	_ openapi.GetMeRequestObject,
) (openapi.GetMeResponseObject, error) {
	caller, err := appidentity.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	profile, err := h.service.GetMe(ctx, caller)
	if err != nil {
		return nil, err
	}

	borrowers := make([]openapi.Borrower, 0, len(profile.Borrowers))
	for _, borrower := range profile.Borrowers {
		borrowers = append(borrowers, openapi.Borrower{
			Kind:              openapi.BorrowerKind(borrower.Kind),
			Id:                borrower.ID,
			DisplayName:       borrower.DisplayName,
			OrganizationAdmin: borrower.OrganizationAdmin,
		})
	}

	return openapi.GetMe200JSONResponse{
		Id:                    profile.ID,
		DisplayName:           profile.DisplayName,
		Role:                  openapi.Role(profile.Role),
		CanCreateOrganization: profile.CanCreateOrganization,
		Borrowers:             borrowers,
	}, nil
}

// ListSSHKeys returns the caller's keys.
func (h *Handler) ListSSHKeys(
	ctx context.Context,
	_ openapi.ListSSHKeysRequestObject,
) (openapi.ListSSHKeysResponseObject, error) {
	caller, err := appidentity.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	views, err := h.service.ListSSHKeys(ctx, caller)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.SSHKey, 0, len(views))
	for _, view := range views {
		items = append(items, toSSHKey(view))
	}

	return openapi.ListSSHKeys200JSONResponse{Items: items}, nil
}

// RegisterSSHKey stores a new key for the caller.
func (h *Handler) RegisterSSHKey(
	ctx context.Context,
	request openapi.RegisterSSHKeyRequestObject,
) (openapi.RegisterSSHKeyResponseObject, error) {
	caller, err := appidentity.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, apperror.Invalid("body", "request.body_required", "request body is required")
	}

	view, err := h.service.RegisterSSHKey(ctx, caller, request.Body.Name, request.Body.PublicKey)
	if err != nil {
		return nil, err
	}

	return openapi.RegisterSSHKey201JSONResponse(toSSHKey(view)), nil
}

// DeleteSSHKey removes one of the caller's keys.
func (h *Handler) DeleteSSHKey(
	ctx context.Context,
	request openapi.DeleteSSHKeyRequestObject,
) (openapi.DeleteSSHKeyResponseObject, error) {
	caller, err := appidentity.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	err = h.service.DeleteSSHKey(ctx, caller, request.SshKeyId)
	if err != nil {
		return nil, err
	}

	return openapi.DeleteSSHKey204Response{}, nil
}

func toSSHKey(view appidentity.SSHKeyView) openapi.SSHKey {
	return openapi.SSHKey{
		Id:          view.ID,
		Name:        view.Name,
		Fingerprint: view.Fingerprint,
		CreatedAt:   view.CreatedAt,
	}
}
