package identity_test

import (
	"errors"
	"testing"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

func TestNewGitHubOrg(t *testing.T) {
	t.Parallel()

	_, err := domain.NewGitHubOrg("123", "pepper")
	if err != nil {
		t.Fatal(err)
	}

	for _, testCase := range []struct {
		name string
		id   string
	}{
		{"empty", ""},
		{"alphabetic", "abc"},
		{"mixed", "12a"},
		{"negative", "-1"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := domain.NewGitHubOrg(testCase.id, "pepper")
			if !errors.Is(err, domain.ErrInvalidGitHubOrg) {
				t.Fatalf("%q: %v", testCase.id, err)
			}
		})
	}
}

func TestGitHubOrganizationRules(t *testing.T) {
	t.Parallel()

	org := githubOrganization(t)

	err := org.RemoveMember(
		"gh-only",
		true,
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrMemberManagedByGitHub) {
		t.Fatalf("github member: %v", err)
	}

	err = org.RemoveMember(
		"invited",
		false,
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrMemberRemovalRequiresLender) {
		t.Fatalf("non-lender: %v", err)
	}

	err = org.RemoveMember(
		"invited",
		true,
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	member, err := domain.NewUser("gh-only", "GitHub", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	err = org.AppointAdmin(&member, nil, orgNow())
	if !errors.Is(err, domain.ErrAdminNotSupported) {
		t.Fatalf("admin: %v", err)
	}

	err = org.AdmitInvitedMember(
		"x",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrInvitationNotSupported) {
		t.Fatalf("invite: %v", err)
	}

	enabled := true

	err = org.UpdateSettings(nil, &enabled)
	if !errors.Is(err, domain.ErrWorkspaceNotSupported) {
		t.Fatalf("workspace: %v", err)
	}

	_, err = org.PreviewGitHubConversion()
	if !errors.Is(err, domain.ErrAlreadyGitHubOrganization) {
		t.Fatalf("preview: %v", err)
	}
}

func TestGitHubConversion(t *testing.T) {
	t.Parallel()

	org := domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:          "org",
		Kind:        domain.OrganizationKindInvitation,
		Name:        "Lab",
		Purpose:     "research",
		Status:      domain.OrganizationStatusApproved,
		ApplicantID: "alice",
		GoogleAccounts: domain.RestoreGoogleAccounts(
			domain.GoogleAccountsWorkspace,
			"example.jp",
		),
		WorkspaceCanCreate: true,
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember("alice", true, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteInvitation, time.Time{}),
				domain.RestoreMembership(domain.MembershipRouteWorkspaceDomain, orgNow()),
			}),
			domain.RestoreOrganizationMember("dave", false, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteWorkspaceDomain, orgNow()),
			}),
		},
		CreatedAt: orgNow(),
		Version:   1,
	})

	preview, err := org.PreviewGitHubConversion()
	if err != nil {
		t.Fatal(err)
	}

	if len(preview.RemovedMembers) != 1 || preview.RemovedMembers[0].UserID() != "dave" ||
		preview.AdminCount != 1 {
		t.Fatalf("preview = %+v", preview)
	}

	githubOrg, err := domain.NewGitHubOrg("42", "pepper")
	if err != nil {
		t.Fatal(err)
	}

	err = org.ConvertToGitHub(githubOrg)
	if err != nil {
		t.Fatal(err)
	}

	alice, ok := org.Member("alice")
	if org.Kind() != domain.OrganizationKindGitHubOrg || !ok || alice.Admin() ||
		alice.HasRoute(domain.MembershipRouteWorkspaceDomain) ||
		org.GoogleAccounts().Mode() != "" || org.WorkspaceMembersCanCreate() {
		t.Fatal("conversion must drop workspace routes, admins and settings")
	}

	if _, ok = org.Member("dave"); ok {
		t.Fatal("workspace-only member must be removed")
	}

	pending := appliedOrganization(t)

	err = pending.ConvertToGitHub(githubOrg)
	if !errors.Is(err, domain.ErrOrganizationNotApproved) {
		t.Fatalf("pending conversion: %v", err)
	}
}
