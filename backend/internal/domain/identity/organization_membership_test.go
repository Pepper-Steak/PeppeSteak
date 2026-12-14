package identity_test

import (
	"errors"
	"testing"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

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

	err = org.AppointAdmin(&lender, domain.UserMemberships(lender.ID(), organizations), orgNow())
	if !errors.Is(err, domain.ErrMemberNotEligible) {
		t.Fatalf("not eligible: %v", err)
	}

	err = org.AppointAdmin(&nobody, domain.UserMemberships(nobody.ID(), organizations), orgNow())
	if !errors.Is(err, domain.ErrOrganizationMemberNotFound) {
		t.Fatalf("missing: %v", err)
	}

	err = org.AppointAdmin(&bob, domain.UserMemberships(bob.ID(), organizations), orgNow())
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

	err = target.AppointAdmin(
		&bob,
		domain.UserMemberships(bob.ID(), []domain.Organization{target, other}),
		orgNow(),
	)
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
