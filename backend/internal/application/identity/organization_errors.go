package identity

import (
	"errors"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

type organizationProblem struct {
	target error
	kind   apperror.Kind
	code   string
	field  string
}

const organizationInvalidCode = "organization.invalid"

// organizationProblems は組織のドメインエラーと API の code の対応（api/openapi.yaml）。
//
//nolint:gochecknoglobals // read-only lookup table
var organizationProblems = []organizationProblem{
	{domain.ErrOrganizationNotFound, apperror.KindNotFound, "organization.not_found", ""},
	{
		domain.ErrOrganizationMemberNotFound,
		apperror.KindNotFound,
		"organization_member.not_found",
		"",
	},
	{domain.ErrInvalidOrganization, apperror.KindInvalid, organizationInvalidCode, ""},
	{domain.ErrInvalidOrganizationName, apperror.KindInvalid, organizationInvalidCode, "name"},
	{
		domain.ErrInvalidOrganizationPurpose,
		apperror.KindInvalid,
		organizationInvalidCode,
		"purpose",
	},
	{
		domain.ErrInvalidGoogleAccounts,
		apperror.KindInvalid,
		"organization.invalid_google_accounts",
		"googleAccounts",
	},
	{domain.ErrInvalidGitHubOrg, apperror.KindInvalid, "github_org.invalid", "githubOrgId"},
	{
		domain.ErrMemberNotEligible,
		apperror.KindInvalid,
		"organization.member_not_eligible",
		"organizationAdmin",
	},
	{
		domain.ErrOrganizationApplicantRequired,
		apperror.KindForbidden,
		"organization.applicant_required",
		"",
	},
	{
		domain.ErrMemberRemovalRequiresLender,
		apperror.KindForbidden,
		apperror.CodeAuthOwnerRequired,
		"",
	},
	{
		domain.ErrOrganizationAlreadyApproved,
		apperror.KindConflict,
		"organization.already_approved",
		"",
	},
	{domain.ErrOrganizationNotApproved, apperror.KindConflict, "organization.not_approved", ""},
	{domain.ErrOrganizationAdminMissing, apperror.KindConflict, "organization.admin_missing", ""},
	{
		domain.ErrInvitationNotSupported,
		apperror.KindConflict,
		"organization.invitation_not_supported",
		"",
	},
	{
		domain.ErrAdminNotSupported,
		apperror.KindConflict,
		"organization.admin_not_supported",
		"",
	},
	{
		domain.ErrWorkspaceNotSupported,
		apperror.KindConflict,
		"organization.workspace_not_supported",
		"",
	},
	{
		domain.ErrAlreadyGitHubOrganization,
		apperror.KindConflict,
		"organization.already_github_org",
		"",
	},
	{domain.ErrOrganizationMemberExists, apperror.KindConflict, "organization.member_exists", ""},
	{domain.ErrLastOrganizationAdmin, apperror.KindConflict, "organization.last_admin", ""},
	{
		domain.ErrMemberManagedByGitHub,
		apperror.KindConflict,
		"organization.member_managed_by_github",
		"",
	},
}

func organizationError(err error) error {
	for _, problem := range organizationProblems {
		if !errors.Is(err, problem.target) {
			continue
		}

		if problem.kind == apperror.KindNotFound {
			return apperror.NotFound(problem.code)
		}

		return &apperror.Error{
			Kind:    problem.kind,
			Code:    problem.code,
			Field:   problem.field,
			Message: problem.target.Error(),
			Cause:   nil,
		}
	}

	return err
}
