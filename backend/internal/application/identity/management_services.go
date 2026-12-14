package identity

import (
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
)

// managementCore shares transaction, authorization, and audit behavior between identity services.
type managementCore struct {
	store ManagementStore
	clock appclock.Clock
	audit appaudit.Logger
}

func newManagementCore(
	store ManagementStore,
	clock appclock.Clock,
	audit appaudit.Logger,
) *managementCore {
	return &managementCore{store: store, clock: clock, audit: audit}
}

type invitationSupport struct {
	secrets InvitationSecrets
}

type organizationSupport struct {
	*managementCore

	invitations invitationSupport
}

// OrganizationService handles organization applications and borrower-visible organization queries.
type OrganizationService struct {
	organizationSupport
}

// NewOrganizationService injects ports for organization applications and queries.
func NewOrganizationService(
	store ManagementStore,
	clock appclock.Clock,
	secrets InvitationSecrets,
	audit appaudit.Logger,
) *OrganizationService {
	return &OrganizationService{
		organizationSupport: newOrganizationSupport(store, clock, secrets, audit),
	}
}

// OrganizationMemberService handles invitations and membership changes within organizations.
type OrganizationMemberService struct {
	organizationSupport

	githubUsers GitHubUsers
}

// NewOrganizationMemberService injects ports for organization members and GitHub user lookup.
func NewOrganizationMemberService(
	store ManagementStore,
	clock appclock.Clock,
	secrets InvitationSecrets,
	audit appaudit.Logger,
	githubUsers GitHubUsers,
) *OrganizationMemberService {
	return &OrganizationMemberService{
		organizationSupport: newOrganizationSupport(store, clock, secrets, audit),
		githubUsers:         githubUsers,
	}
}

// OrganizationAdminService handles lender approval and GitHub organization management.
type OrganizationAdminService struct {
	organizationSupport

	githubInstallations GitHubInstallations
}

// NewOrganizationAdminService injects ports for lender organization management.
func NewOrganizationAdminService(
	store ManagementStore,
	clock appclock.Clock,
	secrets InvitationSecrets,
	audit appaudit.Logger,
	githubInstallations GitHubInstallations,
) *OrganizationAdminService {
	return &OrganizationAdminService{
		organizationSupport: newOrganizationSupport(store, clock, secrets, audit),
		githubInstallations: githubInstallations,
	}
}

func newOrganizationSupport(
	store ManagementStore,
	clock appclock.Clock,
	secrets InvitationSecrets,
	audit appaudit.Logger,
) organizationSupport {
	return organizationSupport{
		managementCore: newManagementCore(store, clock, audit),
		invitations:    invitationSupport{secrets: secrets},
	}
}
