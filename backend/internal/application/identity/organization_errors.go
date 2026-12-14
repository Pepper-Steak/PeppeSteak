package identity

import (
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

const organizationInvalidCode = "organization.invalid"

// organizationErrors は組織のドメインエラーと API の code の対応（api/openapi.yaml）。
// 応答の文言はここで決め、ドメインのエラーの文字列を応答に出さない。
//
//nolint:gochecknoglobals // immutable domain-to-API error lookup table
var organizationErrors = []apperror.Mapping{
	{
		Target: domain.ErrOrganizationNotFound, Kind: apperror.KindNotFound,
		Code: "organization.not_found", Field: "", Message: "",
	},
	{
		Target: domain.ErrOrganizationMemberNotFound, Kind: apperror.KindNotFound,
		Code: "organization_member.not_found", Field: "", Message: "",
	},
	{
		Target: domain.ErrInvalidOrganization, Kind: apperror.KindInvalid,
		Code: organizationInvalidCode, Field: "", Message: "organization is invalid",
	},
	{
		Target: domain.ErrInvalidOrganizationName, Kind: apperror.KindInvalid,
		Code: organizationInvalidCode, Field: "name", Message: "organization name is invalid",
	},
	{
		Target: domain.ErrInvalidOrganizationPurpose, Kind: apperror.KindInvalid,
		Code: organizationInvalidCode, Field: "purpose", Message: "organization purpose is invalid",
	},
	{
		Target: domain.ErrInvalidGoogleAccounts, Kind: apperror.KindInvalid,
		Code: "organization.invalid_google_accounts", Field: "googleAccounts",
		Message: "workspace needs one domain; invited_only takes none",
	},
	{
		Target: domain.ErrInvalidGitHubOrg, Kind: apperror.KindInvalid,
		Code: "github_org.invalid", Field: "githubOrgId", Message: "GitHub org is invalid",
	},
	{
		Target: domain.ErrMemberNotEligible, Kind: apperror.KindInvalid,
		Code: "organization.member_not_eligible", Field: "organizationAdmin",
		Message: "this member cannot become an organization administrator",
	},
	{
		Target: domain.ErrOrganizationApplicantRequired, Kind: apperror.KindForbidden,
		Code: "organization.applicant_required", Field: "",
		Message: "only the applicant can withdraw the application",
	},
	{
		Target: domain.ErrMemberRemovalRequiresLender, Kind: apperror.KindForbidden,
		Code: apperror.CodeAuthOwnerRequired, Field: "",
		Message: "only the lender can remove this member",
	},
	{
		Target:  domain.ErrOrganizationAlreadyApproved,
		Kind:    apperror.KindConflict,
		Code:    "organization.already_approved",
		Field:   "",
		Message: "organization is already approved",
	},
	{
		Target: domain.ErrOrganizationNotApproved, Kind: apperror.KindConflict,
		Code: "organization.not_approved", Field: "", Message: "organization is not approved",
	},
	{
		Target: domain.ErrOrganizationAdminMissing, Kind: apperror.KindConflict,
		Code: "organization.admin_missing", Field: "",
		Message: "organization has no administrator",
	},
	{
		Target: domain.ErrInvitationNotSupported, Kind: apperror.KindConflict,
		Code: "organization.invitation_not_supported", Field: "",
		Message: "organization does not accept invitations",
	},
	{
		Target: domain.ErrAdminNotSupported, Kind: apperror.KindConflict,
		Code: "organization.admin_not_supported", Field: "",
		Message: "organization has no administrators",
	},
	{
		Target: domain.ErrWorkspaceNotSupported, Kind: apperror.KindConflict,
		Code: "organization.workspace_not_supported", Field: "",
		Message: "organization has no workspace policy",
	},
	{
		Target: domain.ErrAlreadyGitHubOrganization, Kind: apperror.KindConflict,
		Code: "organization.already_github_org", Field: "",
		Message: "organization is already linked to GitHub",
	},
	{
		Target: domain.ErrOrganizationMemberExists, Kind: apperror.KindConflict,
		Code: "organization.member_exists", Field: "", Message: "member already exists",
	},
	{
		Target: domain.ErrLastOrganizationAdmin, Kind: apperror.KindConflict,
		Code: "organization.last_admin", Field: "",
		Message: "the last organization administrator cannot be removed",
	},
	{
		Target: domain.ErrMemberManagedByGitHub, Kind: apperror.KindConflict,
		Code: "organization.member_managed_by_github", Field: "",
		Message: "this member is managed by GitHub",
	},
}

func organizationError(err error) error {
	return apperror.Map(err, organizationErrors)
}
