package identity

import (
	"context"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/payload"
)

// AdminListOrganizations converts the HTTP contract to its application use case.
func (h *Handler) AdminListOrganizations(
	ctx context.Context,
	_ openapi.AdminListOrganizationsRequestObject,
) (openapi.AdminListOrganizationsResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.OrganizationAdmin)
	if err != nil {
		return nil, err
	}

	views, err := h.management.OrganizationAdmin.AdminListOrganizations(ctx, caller)
	if err != nil {
		return nil, err
	}

	return openapi.AdminListOrganizations200JSONResponse{Items: toOrganizations(views)}, nil
}

// AdminApproveOrganization converts the HTTP contract to its application use case.
func (h *Handler) AdminApproveOrganization(
	ctx context.Context,
	request openapi.AdminApproveOrganizationRequestObject,
) (openapi.AdminApproveOrganizationResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.OrganizationAdmin)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	view, err := h.management.OrganizationAdmin.AdminApproveOrganization(
		ctx,
		caller,
		request.OrganizationId,
		fromGoogleAccounts(request.Body.GoogleAccounts),
		request.Body.WorkspaceMembersCanCreateOrganizations,
	)
	if err != nil {
		return nil, err
	}

	return openapi.AdminApproveOrganization200JSONResponse(toOrganization(&view)), nil
}

// AdminUpdateOrganization converts the HTTP contract to its application use case.
func (h *Handler) AdminUpdateOrganization(
	ctx context.Context,
	request openapi.AdminUpdateOrganizationRequestObject,
) (openapi.AdminUpdateOrganizationResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.OrganizationAdmin)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	input := app.UpdateOrganizationInput{
		GoogleAccounts:            nil,
		WorkspaceMembersCanCreate: request.Body.WorkspaceMembersCanCreateOrganizations,
	}
	if request.Body.GoogleAccounts != nil {
		google := fromGoogleAccounts(*request.Body.GoogleAccounts)
		input.GoogleAccounts = &google
	}

	view, err := h.management.OrganizationAdmin.AdminUpdateOrganization(
		ctx,
		caller,
		request.OrganizationId,
		input,
	)
	if err != nil {
		return nil, err
	}

	return openapi.AdminUpdateOrganization200JSONResponse(toOrganization(&view)), nil
}

// AdminRejectOrganization converts the HTTP contract to its application use case.
func (h *Handler) AdminRejectOrganization(
	ctx context.Context,
	request openapi.AdminRejectOrganizationRequestObject,
) (openapi.AdminRejectOrganizationResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.OrganizationAdmin)
	if err != nil {
		return nil, err
	}

	err = h.management.OrganizationAdmin.AdminRejectOrganization(
		ctx,
		caller,
		request.OrganizationId,
	)
	if err != nil {
		return nil, err
	}

	return openapi.AdminRejectOrganization204Response{}, nil
}

// AdminListGitHubInstallations converts the HTTP contract to its application use case.
func (h *Handler) AdminListGitHubInstallations(
	ctx context.Context,
	_ openapi.AdminListGitHubInstallationsRequestObject,
) (openapi.AdminListGitHubInstallationsResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.OrganizationAdmin)
	if err != nil {
		return nil, err
	}

	views, err := h.management.OrganizationAdmin.AdminListGitHubInstallations(ctx, caller)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.GitHubInstallation, 0, len(views))
	for _, view := range views {
		items = append(items, openapi.GitHubInstallation{
			GithubOrg:      openapi.GitHubOrgRef{Id: view.Org.ID, Name: view.Org.Name},
			OrganizationId: payload.OptionalString(view.OrganizationID),
		})
	}

	return openapi.AdminListGitHubInstallations200JSONResponse{Items: items}, nil
}

// AdminCreateGitHubOrganization converts the HTTP contract to its application use case.
func (h *Handler) AdminCreateGitHubOrganization(
	ctx context.Context,
	request openapi.AdminCreateGitHubOrganizationRequestObject,
) (openapi.AdminCreateGitHubOrganizationResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.OrganizationAdmin)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	view, err := h.management.OrganizationAdmin.AdminCreateGitHubOrganization(
		ctx,
		caller,
		request.Body.GithubOrgId,
	)
	if err != nil {
		return nil, err
	}

	return openapi.AdminCreateGitHubOrganization201JSONResponse(toOrganization(&view)), nil
}

// AdminPreviewGitHubConversion converts the HTTP contract to its application use case.
func (h *Handler) AdminPreviewGitHubConversion(
	ctx context.Context,
	request openapi.AdminPreviewGitHubConversionRequestObject,
) (openapi.AdminPreviewGitHubConversionResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.OrganizationAdmin)
	if err != nil {
		return nil, err
	}

	view, err := h.management.OrganizationAdmin.AdminPreviewGitHubConversion(
		ctx,
		caller,
		request.OrganizationId,
	)
	if err != nil {
		return nil, err
	}

	return openapi.AdminPreviewGitHubConversion200JSONResponse{
		Confirmation:           view.Confirmation,
		RemovedMembers:         toMembers(view.RemovedMembers),
		OrganizationAdminCount: view.OrganizationAdmins,
		UnusedInvitationCount:  view.UnusedInvitationCount,
	}, nil
}

// AdminConvertOrganizationToGitHub converts the HTTP contract to its application use case.
func (h *Handler) AdminConvertOrganizationToGitHub(
	ctx context.Context,
	request openapi.AdminConvertOrganizationToGitHubRequestObject,
) (openapi.AdminConvertOrganizationToGitHubResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.OrganizationAdmin)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	view, err := h.management.OrganizationAdmin.AdminConvertOrganizationToGitHub(
		ctx,
		caller,
		request.OrganizationId,
		request.Body.GithubOrgId,
		request.Body.Confirmation,
	)
	if err != nil {
		return nil, err
	}

	return openapi.AdminConvertOrganizationToGitHub200JSONResponse(toOrganization(&view)), nil
}
