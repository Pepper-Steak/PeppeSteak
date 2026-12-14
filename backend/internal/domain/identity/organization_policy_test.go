package identity_test

import (
	"testing"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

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

	if domain.CanCreateOrganization(
		&borrower,
		domain.UserMemberships(borrower.ID(), []domain.Organization{org}),
		orgNow(),
	) {
		t.Fatal("revoked workspace member became eligible to create an organization")
	}

	if !org.IsActiveMember("alice", orgNow()) {
		t.Fatal("invitation membership was removed with the workspace route")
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

			got := domain.CanCreateOrganization(
				test.user,
				domain.UserMemberships(test.user.ID(), test.orgs),
				orgNow(),
			)
			if got != test.want {
				t.Fatalf("got %v", got)
			}
		})
	}
}
