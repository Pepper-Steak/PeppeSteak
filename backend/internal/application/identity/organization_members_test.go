package identity_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity/identitytest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

func TestAddGitHubAccountMember(t *testing.T) {
	t.Parallel()

	fixture := newOrganizationFixture(t)
	ctx := t.Context()

	_, err := fixture.members.LookupGitHubUser(ctx, fixture.bob, fixture.orgID, "octocat")
	requireCode(t, err, "organization.not_found")

	if fixture.github.calls != 0 {
		t.Fatal("GitHub must not be read before authorization")
	}

	account, err := fixture.members.LookupGitHubUser(ctx, fixture.alice, fixture.orgID, "octocat")
	if err != nil || account.ID != "583231" {
		t.Fatalf("lookup = %+v %v", account, err)
	}

	_, err = fixture.members.LookupGitHubUser(ctx, fixture.alice, fixture.orgID, "missing")
	requireCode(t, err, "github_user.not_found")

	_, err = fixture.members.LookupGitHubUser(ctx, fixture.alice, fixture.orgID, "rate-limited")
	requireCode(t, err, "github.unavailable")

	if !errors.Is(err, app.ErrGitHubUnavailable) {
		t.Fatalf("the upstream failure must stay in the error for the log: %v", err)
	}

	member, err := fixture.members.AddOrganizationMember(
		ctx,
		fixture.alice,
		fixture.orgID,
		"583231",
	)
	if err != nil {
		t.Fatal(err)
	}

	if member.DisplayName != "octocat" || member.OrganizationAdmin || !member.Active {
		t.Fatalf("member = %+v", member)
	}

	fixture.github.accounts["long-name"] = app.GitHubAccount{
		ID: "long-name", Login: "short-login", Name: strings.Repeat("x", 70),
	}

	longNameMember, err := fixture.members.AddOrganizationMember(
		ctx,
		fixture.alice,
		fixture.orgID,
		"long-name",
	)
	if err != nil || longNameMember.DisplayName != "short-login" {
		t.Fatalf("long GitHub name fallback = %+v, %v", longNameMember, err)
	}

	fixture.github.accounts["blank-name"] = app.GitHubAccount{
		ID: "blank-name", Login: "blank-login", Name: "  ",
	}

	blankNameMember, err := fixture.members.AddOrganizationMember(
		ctx,
		fixture.alice,
		fixture.orgID,
		"blank-name",
	)
	if err != nil || blankNameMember.DisplayName != "blank-login" {
		t.Fatalf("blank GitHub name fallback = %+v, %v", blankNameMember, err)
	}

	user, err := fixture.store.FindUserByExternalIdentity(ctx, app.GitHubIssuer, "583231")
	if err != nil || string(user.ID()) != member.UserID {
		t.Fatalf("external identity not linked: %v", err)
	}

	_, err = fixture.members.AddOrganizationMember(ctx, fixture.alice, fixture.orgID, "583231")
	requireCode(t, err, "organization.member_exists")

	// GitHub のアカウントで加えた人は招待の経路を持つので、組織の管理者に指名できる。
	promoted, err := fixture.members.UpdateOrganizationMember(
		ctx, fixture.alice, fixture.orgID, member.UserID,
		app.UpdateOrganizationMemberInput{OrganizationAdmin: true},
	)
	if err != nil || !promoted.OrganizationAdmin {
		t.Fatalf("promote = %+v %v", promoted, err)
	}
}

func TestOrganizationMemberAuthorization(t *testing.T) {
	t.Parallel()

	fixture := newOrganizationFixture(t)
	ctx := t.Context()

	invitation, err := fixture.members.CreateOrganizationInvitation(
		ctx, fixture.alice, fixture.orgID, "Carol",
	)
	if err != nil {
		t.Fatal(err)
	}

	carol := appactor.Principal{UserID: invitation.UserID, Role: "borrower"}

	organization := fixture.store.Organizations[domain.OrganizationID(fixture.orgID)]

	err = organization.AdmitInvitedMember(
		domain.UserID(carol.UserID),
		time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC),
		domain.EligibleOrganizationAdmins{"alice": true},
	)
	if err != nil {
		t.Fatal(err)
	}

	fixture.store.Organizations[organization.ID()] = organization

	_, err = fixture.members.CreateOrganizationInvitation(ctx, carol, fixture.orgID, "Dave")
	requireCode(t, err, "organization.admin_required")

	err = fixture.members.RemoveOrganizationMember(ctx, carol, fixture.orgID, "alice")
	requireCode(t, err, "organization.admin_required")

	err = fixture.members.RemoveOrganizationMember(ctx, carol, fixture.orgID, carol.UserID)
	if err != nil {
		t.Fatalf("self leave: %v", err)
	}

	if fixture.store.IsMember(domain.OrganizationID(fixture.orgID), domain.UserID(carol.UserID)) {
		t.Fatal("carol must have left")
	}

	_, err = fixture.members.ListOrganizationMembers(ctx, carol, fixture.orgID)
	requireCode(t, err, "organization.not_found")
}

func TestOrganizationAuthorizationRetriesConflicts(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		conflicts int
		wantCalls int
		wantCode  string
	}{
		{name: "recovers", conflicts: 2, wantCalls: 3, wantCode: ""},
		{name: "exhausted", conflicts: 3, wantCalls: 3, wantCode: "request.concurrent_update"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newOrganizationFixture(t)
			store := &conflictingStore{
				ManagementStore: fixture.store,
				conflicts:       test.conflicts,
				calls:           0,
			}
			audit := &auditEvents{events: nil}
			deps := &identitytest.Dependencies{}
			service := app.NewOrganizationMemberService(store, deps, deps, audit, fixture.github)

			account, err := service.LookupGitHubUser(
				t.Context(),
				fixture.alice,
				fixture.orgID,
				"octocat",
			)
			if store.calls != test.wantCalls {
				t.Fatalf("transactions = %d, want %d", store.calls, test.wantCalls)
			}

			if test.wantCode == "" {
				if err != nil || account.ID != "583231" {
					t.Fatalf("lookup = %+v %v", account, err)
				}

				return
			}

			requireCode(t, err, test.wantCode)

			if fixture.github.calls != 0 || len(audit.events) != 1 ||
				audit.events[0].Reason != test.wantCode {
				t.Fatalf("github calls = %d, audit = %+v", fixture.github.calls, audit.events)
			}
		})
	}
}
