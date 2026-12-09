package identity_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

func orgNow() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }

func invitedOnly(t *testing.T) domain.GoogleAccounts {
	t.Helper()

	google, err := domain.NewGoogleAccounts(domain.GoogleAccountsInvitedOnly, "")
	if err != nil {
		t.Fatal(err)
	}

	return google
}

func appliedOrganization(t *testing.T) domain.Organization {
	t.Helper()

	org, err := domain.ApplyOrganization(
		"org-lab",
		"Lab",
		"research",
		invitedOnly(t),
		"alice",
		orgNow(),
	)
	if err != nil {
		t.Fatal(err)
	}

	return org
}

func approvedOrganization(t *testing.T) domain.Organization {
	t.Helper()

	org := appliedOrganization(t)

	err := org.Approve(invitedOnly(t), false)
	if err != nil {
		t.Fatal(err)
	}

	return org
}

func TestNewGoogleAccounts(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		mode   domain.GoogleAccountMode
		domain string
		want   string
		ok     bool
	}{
		{"invited only", domain.GoogleAccountsInvitedOnly, "", "", true},
		{"invited only with domain", domain.GoogleAccountsInvitedOnly, "example.ac.jp", "", false},
		{"workspace", domain.GoogleAccountsWorkspace, " Example.AC.jp ", "example.ac.jp", true},
		{"workspace without domain", domain.GoogleAccountsWorkspace, "", "", false},
		{"workspace without dot", domain.GoogleAccountsWorkspace, "localhost", "", false},
		{"workspace with space", domain.GoogleAccountsWorkspace, "a b.jp", "", false},
		{"workspace with double dot", domain.GoogleAccountsWorkspace, "a..jp", "", false},
		{"workspace label starts with hyphen", domain.GoogleAccountsWorkspace, "-lab.example.jp", "", false},
		{"workspace label ends with hyphen", domain.GoogleAccountsWorkspace, "lab-.example.jp", "", false},
		{"workspace label is too long", domain.GoogleAccountsWorkspace, strings.Repeat("a", 64) + ".jp", "", false},
		{
			"workspace domain is too long", domain.GoogleAccountsWorkspace,
			strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." +
				strings.Repeat("c", 63) + "." + strings.Repeat("d", 63), "", false,
		},
		{"unknown", "all", "", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			google, err := domain.NewGoogleAccounts(test.mode, test.domain)
			if (err == nil) != test.ok {
				t.Fatalf("err = %v", err)
			}

			if test.ok && google.Domain() != test.want {
				t.Fatalf("domain = %q", google.Domain())
			}
		})
	}
}

func TestNewGitHubOrg(t *testing.T) {
	t.Parallel()

	_, err := domain.NewGitHubOrg("123", "pepper")
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{"", "abc", "12a", "-1"} {
		_, err = domain.NewGitHubOrg(id, "pepper")
		if !errors.Is(err, domain.ErrInvalidGitHubOrg) {
			t.Fatalf("%q: %v", id, err)
		}
	}
}

func TestApplyOrganizationValidation(t *testing.T) {
	t.Parallel()

	google := invitedOnly(t)

	for _, test := range []struct {
		name, orgName, purpose string
		applicant              domain.UserID
		want                   error
	}{
		{"empty name", "", "research", "alice", domain.ErrInvalidOrganizationName},
		{"blank name", "  ", "research", "alice", domain.ErrInvalidOrganizationName},
		{"long name", strings.Repeat("a", 65), "research", "alice", domain.ErrInvalidOrganizationName},
		{"control in name", "La\x00b", "research", "alice", domain.ErrInvalidOrganizationName},
		{"empty purpose", "Lab", "", "alice", domain.ErrInvalidOrganizationPurpose},
		{"long purpose", "Lab", strings.Repeat("a", 501), "alice", domain.ErrInvalidOrganizationPurpose},
		{"no applicant", "Lab", "research", "", domain.ErrInvalidOrganization},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := domain.ApplyOrganization(
				"org",
				test.orgName,
				test.purpose,
				google,
				test.applicant,
				orgNow(),
			)
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v", err)
			}
		})
	}

	_, err := domain.ApplyOrganization(
		"org",
		"Lab",
		"multi\nline purpose",
		google,
		"alice",
		orgNow(),
	)
	if err != nil {
		t.Fatalf("newline in purpose: %v", err)
	}
}

func TestWorkspaceMembershipEndsWhenPolicyChanges(t *testing.T) {
	t.Parallel()

	workspace, err := domain.NewGoogleAccounts(domain.GoogleAccountsWorkspace, "example.ac.jp")
	if err != nil {
		t.Fatal(err)
	}

	base := appliedOrganization(t)

	err = base.Approve(workspace, true)
	if err != nil {
		t.Fatal(err)
	}

	org := domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID: base.ID(), Kind: base.Kind(), Name: base.Name(), Purpose: base.Purpose(),
		Status: base.Status(), ApplicantID: base.ApplicantID(), GoogleAccounts: workspace,
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember("alice", true, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteInvitation, time.Time{}),
			}),
			domain.RestoreOrganizationMember("bob", false, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteWorkspaceDomain, orgNow()),
			}),
		},
		CreatedAt: base.CreatedAt(), Version: base.Version(),
	})

	invitedOnly := invitedOnly(t)

	err = org.UpdateSettings(&invitedOnly, nil)
	if err != nil {
		t.Fatal(err)
	}

	bob, ok := org.Member("bob")
	if !ok || bob.Active(orgNow()) || !bob.HasRoute(domain.MembershipRouteWorkspaceDomain) {
		t.Fatal("workspace membership must be inactive while retaining its origin")
	}

	borrower, err := domain.NewUser("bob", "Bob", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	if domain.CanCreateOrganization(&borrower, []domain.Organization{org}, orgNow()) {
		t.Fatal("revoked workspace member became eligible to create an organization")
	}

	if !org.IsActiveMember("alice", orgNow()) {
		t.Fatal("invitation membership was removed with the workspace route")
	}
}

func TestApplyMakesApplicantFirstAdmin(t *testing.T) {
	t.Parallel()

	org := appliedOrganization(t)

	if org.Status() != domain.OrganizationStatusPending ||
		org.Kind() != domain.OrganizationKindInvitation {
		t.Fatalf("state = %s %s", org.Status(), org.Kind())
	}

	if !org.HasActiveAdminRole("alice", orgNow()) || org.ActiveMemberCount(orgNow()) != 1 {
		t.Fatal("applicant must be the first administrator")
	}

	err := org.CheckInvitationIssuance(
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrOrganizationNotApproved) {
		t.Fatalf("pending invitation: %v", err)
	}
}

func TestWithdrawalAndRejection(t *testing.T) {
	t.Parallel()

	org := appliedOrganization(t)

	err := org.CheckWithdrawal("bob")
	if !errors.Is(err, domain.ErrOrganizationApplicantRequired) {
		t.Fatalf("other user: %v", err)
	}

	err = org.CheckWithdrawal("alice")
	if err != nil {
		t.Fatal(err)
	}

	err = org.CheckRejection()
	if err != nil {
		t.Fatal(err)
	}

	approved := approvedOrganization(t)

	err = approved.CheckWithdrawal("alice")
	if !errors.Is(err, domain.ErrOrganizationAlreadyApproved) {
		t.Fatalf("approved withdrawal: %v", err)
	}

	err = approved.CheckRejection()
	if !errors.Is(err, domain.ErrOrganizationAlreadyApproved) {
		t.Fatalf("approved rejection: %v", err)
	}

	err = approved.Approve(invitedOnly(t), false)
	if !errors.Is(err, domain.ErrOrganizationAlreadyApproved) {
		t.Fatalf("approve twice: %v", err)
	}
}

func TestInvitationMembers(t *testing.T) {
	t.Parallel()

	org := approvedOrganization(t)

	err := org.AdmitInvitedMember(
		"bob",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = org.AdmitInvitedMember(
		"bob",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatalf("idempotent admission: %v", err)
	}

	err = org.AddGitHubAccount(
		"bob",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrOrganizationMemberExists) {
		t.Fatalf("duplicate: %v", err)
	}

	err = org.AddGitHubAccount(
		"carol",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	if org.ActiveMemberCount(orgNow()) != 3 || org.HasActiveAdminRole("bob", orgNow()) {
		t.Fatalf("members = %d", org.ActiveMemberCount(orgNow()))
	}
}

func TestAppointAndDismissAdmin(t *testing.T) {
	t.Parallel()

	org := approvedOrganization(t)

	err := org.AdmitInvitedMember(
		"bob",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	bob, err := domain.NewUser("bob", "Bob", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	lender, err := domain.NewUser("bob", "Bob", domain.RoleOwner)
	if err != nil {
		t.Fatal(err)
	}

	nobody, err := domain.NewUser("nobody", "Nobody", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	organizations := []domain.Organization{org}

	err = org.DismissAdmin(
		"alice",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrLastOrganizationAdmin) {
		t.Fatalf("last admin: %v", err)
	}

	err = org.AppointAdmin(&lender, organizations, orgNow())
	if !errors.Is(err, domain.ErrMemberNotEligible) {
		t.Fatalf("not eligible: %v", err)
	}

	err = org.AppointAdmin(&nobody, organizations, orgNow())
	if !errors.Is(err, domain.ErrOrganizationMemberNotFound) {
		t.Fatalf("missing: %v", err)
	}

	err = org.AppointAdmin(&bob, organizations, orgNow())
	if err != nil {
		t.Fatal(err)
	}

	err = org.DismissAdmin(
		"alice",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatalf("dismiss with another admin: %v", err)
	}

	if org.HasActiveAdminRole("alice", orgNow()) || !org.HasActiveAdminRole("bob", orgNow()) ||
		org.AdminCount() != 1 {
		t.Fatal("admin flags not updated")
	}
}

func TestExpiredWorkspaceAdminDoesNotCountAsActiveAdmin(t *testing.T) {
	t.Parallel()

	org := domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:             "org",
		Kind:           domain.OrganizationKindInvitation,
		Status:         domain.OrganizationStatusApproved,
		GoogleAccounts: domain.RestoreGoogleAccounts(domain.GoogleAccountsWorkspace, "example.jp"),
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember("alice", true, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteInvitation, time.Time{}),
			}),
			domain.RestoreOrganizationMember("bob", true, []domain.Membership{
				domain.RestoreMembership(
					domain.MembershipRouteWorkspaceDomain,
					orgNow().Add(-8*24*time.Hour),
				),
			}),
		},
		CreatedAt: orgNow(),
		Version:   1,
	})

	if org.ActiveAdminCount(
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	) != 1 {
		t.Fatal("expired workspace administrator counted as active")
	}

	err := org.DismissAdmin(
		"alice",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrLastOrganizationAdmin) {
		t.Fatalf("dismiss active last administrator: %v", err)
	}

	err = org.RemoveMember(
		"alice",
		false,
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrLastOrganizationAdmin) {
		t.Fatalf("remove active last administrator: %v", err)
	}
}

func TestOrganizationWithoutAnActiveAdminCannotAcceptInvitations(t *testing.T) {
	t.Parallel()

	org := domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:             "org",
		Kind:           domain.OrganizationKindInvitation,
		Status:         domain.OrganizationStatusApproved,
		GoogleAccounts: domain.RestoreGoogleAccounts(domain.GoogleAccountsWorkspace, "example.jp"),
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember("alice", true, []domain.Membership{
				domain.RestoreMembership(
					domain.MembershipRouteWorkspaceDomain,
					orgNow().Add(-8*24*time.Hour),
				),
			}),
		},
		CreatedAt: orgNow(),
		Version:   1,
	})

	err := org.CheckInvitationIssuance(
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrOrganizationAdminMissing) {
		t.Fatalf("invitation issuance without an active admin: %v", err)
	}
}

func TestCannotAppointAnInactiveMemberAsAdministrator(t *testing.T) {
	t.Parallel()

	target := domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:             "target",
		Kind:           domain.OrganizationKindInvitation,
		Status:         domain.OrganizationStatusApproved,
		GoogleAccounts: domain.RestoreGoogleAccounts(domain.GoogleAccountsWorkspace, "example.jp"),
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember("alice", true, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteInvitation, time.Time{}),
			}),
			domain.RestoreOrganizationMember("bob", false, []domain.Membership{
				domain.RestoreMembership(
					domain.MembershipRouteWorkspaceDomain,
					orgNow().Add(-8*24*time.Hour),
				),
			}),
		},
		CreatedAt: orgNow(),
		Version:   1,
	})

	other := approvedOrganization(t)

	err := other.AdmitInvitedMember(
		"bob",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	bob, err := domain.NewUser("bob", "Bob", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	err = target.AppointAdmin(&bob, []domain.Organization{target, other}, orgNow())
	if !errors.Is(err, domain.ErrMemberNotEligible) {
		t.Fatalf("appoint inactive member: %v", err)
	}
}

func TestRemoveMember(t *testing.T) {
	t.Parallel()

	org := approvedOrganization(t)

	err := org.AdmitInvitedMember(
		"bob",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = org.RemoveMember(
		"alice",
		false,
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrLastOrganizationAdmin) {
		t.Fatalf("last admin: %v", err)
	}

	err = org.RemoveMember(
		"bob",
		false,
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := org.Member("bob"); ok {
		t.Fatal("bob must be removed")
	}

	err = org.RemoveMember(
		"bob",
		false,
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrOrganizationMemberNotFound) {
		t.Fatalf("removed twice: %v", err)
	}

	if len(org.Excluded()) != 0 {
		t.Fatal("invitation members are not excluded")
	}
}

func TestWorkspaceMemberRemovalExcludes(t *testing.T) {
	t.Parallel()

	org := domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:             "org",
		Kind:           domain.OrganizationKindInvitation,
		Name:           "Lab",
		Purpose:        "research",
		Status:         domain.OrganizationStatusApproved,
		ApplicantID:    "alice",
		GoogleAccounts: domain.RestoreGoogleAccounts(domain.GoogleAccountsWorkspace, "example.jp"),
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember("alice", true, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteInvitation, time.Time{}),
			}),
			domain.RestoreOrganizationMember("dave", false, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteWorkspaceDomain, orgNow()),
			}),
		},
		CreatedAt: orgNow(),
		Version:   1,
	})

	err := org.RemoveMember(
		"dave",
		false,
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	if excluded := org.Excluded(); len(excluded) != 1 || excluded[0] != "dave" {
		t.Fatalf("excluded = %v", excluded)
	}

	err = org.AdmitInvitedMember(
		"dave",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(org.Excluded()) != 0 {
		t.Fatal("explicit invitation lifts the exclusion")
	}
}

func githubOrganization(t *testing.T) domain.Organization {
	t.Helper()

	return domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:        "org-gh",
		Kind:      domain.OrganizationKindGitHubOrg,
		Name:      "pepper",
		Status:    domain.OrganizationStatusApproved,
		GitHubOrg: domain.RestoreGitHubOrg("42", "pepper"),
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember("gh-only", false, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteGitHubOrg, orgNow()),
			}),
			domain.RestoreOrganizationMember("invited", false, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteInvitation, time.Time{}),
			}),
		},
		CreatedAt: orgNow(),
		Version:   1,
	})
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

func TestMembershipLifetime(t *testing.T) {
	t.Parallel()

	github := domain.RestoreMembership(domain.MembershipRouteGitHubOrg, orgNow())
	if !github.Active(orgNow().Add(24*time.Hour-time.Nanosecond)) ||
		github.Active(orgNow().Add(24*time.Hour)) {
		t.Fatal("github membership lasts 24 hours")
	}

	workspace := domain.RestoreMembership(domain.MembershipRouteWorkspaceDomain, orgNow())
	if !workspace.Active(orgNow().Add(7*24*time.Hour-time.Nanosecond)) ||
		workspace.Active(orgNow().Add(7*24*time.Hour)) {
		t.Fatal("workspace membership lasts 7 days")
	}

	invitation := domain.RestoreMembership(domain.MembershipRouteInvitation, time.Time{})
	if !invitation.Active(orgNow().Add(1000 * time.Hour)) {
		t.Fatal("invitation membership lasts until removed")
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

func TestCanCreateOrganization(t *testing.T) {
	t.Parallel()

	borrower, err := domain.NewUser("bob", "Bob", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	personallyInvited := borrower.WithPersonalInvitation()

	owner, err := domain.NewUser("owner", "Owner", domain.RoleOwner)
	if err != nil {
		t.Fatal(err)
	}

	workspaceOrg := func(canCreate bool) domain.Organization {
		return domain.RestoreOrganization(&domain.OrganizationSnapshot{
			ID:                 "org",
			Kind:               domain.OrganizationKindInvitation,
			Status:             domain.OrganizationStatusApproved,
			WorkspaceCanCreate: canCreate,
			Members: []domain.OrganizationMember{
				domain.RestoreOrganizationMember("bob", false, []domain.Membership{
					domain.RestoreMembership(domain.MembershipRouteWorkspaceDomain, orgNow()),
				}),
			},
			CreatedAt: orgNow(),
			Version:   1,
		})
	}

	invited := approvedOrganization(t)

	err = invited.AdmitInvitedMember(
		"bob",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name string
		user *domain.User
		orgs []domain.Organization
		want bool
	}{
		{"personal borrower", &personallyInvited, nil, true},
		{"no invitation or current membership", &borrower, nil, false},
		{"owner", &owner, nil, false},
		{"invitation member", &borrower, []domain.Organization{invited}, true},
		{"github only", &borrower, []domain.Organization{githubOrganizationWith(t, "bob")}, false},
		{"workspace not allowed", &borrower, []domain.Organization{workspaceOrg(false)}, false},
		{"workspace allowed", &borrower, []domain.Organization{workspaceOrg(true)}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := domain.CanCreateOrganization(test.user, test.orgs, orgNow())
			if got != test.want {
				t.Fatalf("got %v", got)
			}
		})
	}
}

func githubOrganizationWith(t *testing.T, userID domain.UserID) domain.Organization {
	t.Helper()

	return domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:        "org-gh",
		Kind:      domain.OrganizationKindGitHubOrg,
		Status:    domain.OrganizationStatusApproved,
		GitHubOrg: domain.RestoreGitHubOrg("42", "pepper"),
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember(userID, false, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteGitHubOrg, orgNow()),
			}),
		},
		CreatedAt: orgNow(),
		Version:   1,
	})
}
