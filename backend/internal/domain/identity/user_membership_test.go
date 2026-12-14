package identity_test

import (
	"testing"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

func TestUserMembershipsKeepOnlyTheUsersOwnMembership(t *testing.T) {
	t.Parallel()

	shared := approvedOrganization(t)

	err := shared.AdmitInvitedMember(
		"bob",
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	memberships := domain.UserMemberships(
		"bob",
		[]domain.Organization{shared, githubOrganizationWith(t, "carol")},
	)
	if len(memberships) != 1 {
		t.Fatalf("memberships = %d, want only the organization bob belongs to", len(memberships))
	}

	membership := &memberships[0]
	if membership.OrganizationID() != shared.ID() || !membership.Approved() ||
		!membership.Active(orgNow()) || membership.ActiveAdmin(orgNow()) {
		t.Fatalf("membership = %+v", membership)
	}

	if len(shared.Members()) != 2 {
		t.Fatal("building memberships changed the organization")
	}
}
