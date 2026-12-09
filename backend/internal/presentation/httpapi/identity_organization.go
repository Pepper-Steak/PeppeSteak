package httpapi

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// ListOrganizations forwards to the identity context.
func (s Server) ListOrganizations(
	ctx context.Context,
	request openapi.ListOrganizationsRequestObject,
) (openapi.ListOrganizationsResponseObject, error) {
	return s.identity.ListOrganizations(ctx, request)
}

// ApplyOrganization forwards to the identity context.
func (s Server) ApplyOrganization(
	ctx context.Context,
	request openapi.ApplyOrganizationRequestObject,
) (openapi.ApplyOrganizationResponseObject, error) {
	return s.identity.ApplyOrganization(ctx, request)
}

// GetOrganization forwards to the identity context.
func (s Server) GetOrganization(
	ctx context.Context,
	request openapi.GetOrganizationRequestObject,
) (openapi.GetOrganizationResponseObject, error) {
	return s.identity.GetOrganization(ctx, request)
}

// WithdrawOrganizationApplication forwards to the identity context.
func (s Server) WithdrawOrganizationApplication(
	ctx context.Context,
	request openapi.WithdrawOrganizationApplicationRequestObject,
) (openapi.WithdrawOrganizationApplicationResponseObject, error) {
	return s.identity.WithdrawOrganizationApplication(ctx, request)
}

// ListOrganizationMembers forwards to the identity context.
func (s Server) ListOrganizationMembers(
	ctx context.Context,
	request openapi.ListOrganizationMembersRequestObject,
) (openapi.ListOrganizationMembersResponseObject, error) {
	return s.identity.ListOrganizationMembers(ctx, request)
}

// AddOrganizationMember forwards to the identity context.
func (s Server) AddOrganizationMember(
	ctx context.Context,
	request openapi.AddOrganizationMemberRequestObject,
) (openapi.AddOrganizationMemberResponseObject, error) {
	return s.identity.AddOrganizationMember(ctx, request)
}

// UpdateOrganizationMember forwards to the identity context.
func (s Server) UpdateOrganizationMember(
	ctx context.Context,
	request openapi.UpdateOrganizationMemberRequestObject,
) (openapi.UpdateOrganizationMemberResponseObject, error) {
	return s.identity.UpdateOrganizationMember(ctx, request)
}

// RemoveOrganizationMember forwards to the identity context.
func (s Server) RemoveOrganizationMember(
	ctx context.Context,
	request openapi.RemoveOrganizationMemberRequestObject,
) (openapi.RemoveOrganizationMemberResponseObject, error) {
	return s.identity.RemoveOrganizationMember(ctx, request)
}

// CreateOrganizationInvitation forwards to the identity context.
func (s Server) CreateOrganizationInvitation(
	ctx context.Context,
	request openapi.CreateOrganizationInvitationRequestObject,
) (openapi.CreateOrganizationInvitationResponseObject, error) {
	return s.identity.CreateOrganizationInvitation(ctx, request)
}

// LookupGitHubUser forwards to the identity context.
func (s Server) LookupGitHubUser(
	ctx context.Context,
	request openapi.LookupGitHubUserRequestObject,
) (openapi.LookupGitHubUserResponseObject, error) {
	return s.identity.LookupGitHubUser(ctx, request)
}

// AdminListOrganizations forwards to the identity context.
func (s Server) AdminListOrganizations(
	ctx context.Context,
	request openapi.AdminListOrganizationsRequestObject,
) (openapi.AdminListOrganizationsResponseObject, error) {
	return s.identity.AdminListOrganizations(ctx, request)
}

// AdminApproveOrganization forwards to the identity context.
func (s Server) AdminApproveOrganization(
	ctx context.Context,
	request openapi.AdminApproveOrganizationRequestObject,
) (openapi.AdminApproveOrganizationResponseObject, error) {
	return s.identity.AdminApproveOrganization(ctx, request)
}

// AdminUpdateOrganization forwards to the identity context.
func (s Server) AdminUpdateOrganization(
	ctx context.Context,
	request openapi.AdminUpdateOrganizationRequestObject,
) (openapi.AdminUpdateOrganizationResponseObject, error) {
	return s.identity.AdminUpdateOrganization(ctx, request)
}

// AdminRejectOrganization forwards to the identity context.
func (s Server) AdminRejectOrganization(
	ctx context.Context,
	request openapi.AdminRejectOrganizationRequestObject,
) (openapi.AdminRejectOrganizationResponseObject, error) {
	return s.identity.AdminRejectOrganization(ctx, request)
}

// AdminListGitHubInstallations forwards to the identity context.
func (s Server) AdminListGitHubInstallations(
	ctx context.Context,
	request openapi.AdminListGitHubInstallationsRequestObject,
) (openapi.AdminListGitHubInstallationsResponseObject, error) {
	return s.identity.AdminListGitHubInstallations(ctx, request)
}

// AdminCreateGitHubOrganization forwards to the identity context.
func (s Server) AdminCreateGitHubOrganization(
	ctx context.Context,
	request openapi.AdminCreateGitHubOrganizationRequestObject,
) (openapi.AdminCreateGitHubOrganizationResponseObject, error) {
	return s.identity.AdminCreateGitHubOrganization(ctx, request)
}

// AdminPreviewGitHubConversion forwards to the identity context.
func (s Server) AdminPreviewGitHubConversion(
	ctx context.Context,
	request openapi.AdminPreviewGitHubConversionRequestObject,
) (openapi.AdminPreviewGitHubConversionResponseObject, error) {
	return s.identity.AdminPreviewGitHubConversion(ctx, request)
}

// AdminConvertOrganizationToGitHub forwards to the identity context.
func (s Server) AdminConvertOrganizationToGitHub(
	ctx context.Context,
	request openapi.AdminConvertOrganizationToGitHubRequestObject,
) (openapi.AdminConvertOrganizationToGitHubResponseObject, error) {
	return s.identity.AdminConvertOrganizationToGitHub(ctx, request)
}
