package identity_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity/identitytest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

type fakeGitHub struct {
	accounts      map[string]app.GitHubAccount
	installations []app.GitHubOrgRef
	calls         int
}

func (f *fakeGitHub) FindByLogin(_ context.Context, login string) (app.GitHubAccount, error) {
	f.calls++

	for _, account := range f.accounts {
		if account.Login == login {
			return account, nil
		}
	}

	return app.GitHubAccount{}, app.ErrGitHubUserNotFound
}

func (f *fakeGitHub) FindByID(_ context.Context, id string) (app.GitHubAccount, error) {
	f.calls++

	account, ok := f.accounts[id]
	if !ok {
		return app.GitHubAccount{}, app.ErrGitHubUserNotFound
	}

	return account, nil
}

func (f *fakeGitHub) ListInstallations(context.Context) ([]app.GitHubOrgRef, error) {
	f.calls++

	return f.installations, nil
}

type organizationFixture struct {
	service *app.ManagementService
	store   *identitytest.Store
	github  *fakeGitHub
	owner   app.Principal
	alice   app.Principal
	bob     app.Principal
	orgID   string
}

func newOrganizationFixture(t *testing.T) organizationFixture {
	t.Helper()

	store := identitytest.NewStore()
	store.Users["alice"] = domain.RestoreUser("alice", "Alice", domain.RoleBorrower, nil, 1).
		WithPersonalInvitation()
	store.Users["bob"] = domain.RestoreUser("bob", "Bob", domain.RoleBorrower, nil, 1).
		WithPersonalInvitation()

	github := &fakeGitHub{
		accounts: map[string]app.GitHubAccount{
			"583231": {ID: "583231", Login: "octocat", Name: "", AvatarURL: "https://a/1"},
		},
		installations: []app.GitHubOrgRef{{ID: "42", Name: "pepper"}},
		calls:         0,
	}
	deps := &identitytest.Dependencies{}
	service := app.NewManagementService(store, deps, deps, nil).WithGitHub(github, github)

	fixture := organizationFixture{
		service: service,
		store:   store,
		github:  github,
		owner:   app.Principal{UserID: "owner", Role: "owner"},
		alice:   app.Principal{UserID: "alice", Role: "borrower"},
		bob:     app.Principal{UserID: "bob", Role: "borrower"},
		orgID:   "",
	}

	view, err := service.ApplyOrganization(t.Context(), fixture.alice, app.ApplyOrganizationInput{
		Name:           "Lab",
		Purpose:        "research",
		GoogleAccounts: app.GoogleAccountsInput{Mode: "invited_only", Domain: ""},
	})
	if err != nil {
		t.Fatal(err)
	}

	fixture.orgID = view.ID

	_, err = service.AdminApproveOrganization(
		t.Context(),
		fixture.owner,
		view.ID,
		app.GoogleAccountsInput{Mode: "invited_only", Domain: ""},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	return fixture
}

func requireCode(t *testing.T, err error, code string) {
	t.Helper()

	problem, ok := apperror.As(err)
	if !ok || problem.Code != code {
		t.Fatalf("err = %v, want %s", err, code)
	}
}

func TestAddGitHubAccountMember(t *testing.T) {
	t.Parallel()

	fixture := newOrganizationFixture(t)
	ctx := t.Context()

	_, err := fixture.service.LookupGitHubUser(ctx, fixture.bob, fixture.orgID, "octocat")
	requireCode(t, err, "organization.not_found")

	if fixture.github.calls != 0 {
		t.Fatal("GitHub must not be read before authorization")
	}

	account, err := fixture.service.LookupGitHubUser(ctx, fixture.alice, fixture.orgID, "octocat")
	if err != nil || account.ID != "583231" {
		t.Fatalf("lookup = %+v %v", account, err)
	}

	_, err = fixture.service.LookupGitHubUser(ctx, fixture.alice, fixture.orgID, "missing")
	requireCode(t, err, "github_user.not_found")

	member, err := fixture.service.AddOrganizationMember(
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

	longNameMember, err := fixture.service.AddOrganizationMember(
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

	blankNameMember, err := fixture.service.AddOrganizationMember(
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

	_, err = fixture.service.AddOrganizationMember(ctx, fixture.alice, fixture.orgID, "583231")
	requireCode(t, err, "organization.member_exists")

	// GitHub のアカウントで加えた人は招待の経路を持つので、組織の管理者に指名できる。
	promoted, err := fixture.service.UpdateOrganizationMember(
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

	invitation, err := fixture.service.CreateOrganizationInvitation(
		ctx, fixture.alice, fixture.orgID, "Carol",
	)
	if err != nil {
		t.Fatal(err)
	}

	carol := app.Principal{UserID: invitation.UserID, Role: "borrower"}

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

	_, err = fixture.service.CreateOrganizationInvitation(ctx, carol, fixture.orgID, "Dave")
	requireCode(t, err, "organization.admin_required")

	err = fixture.service.RemoveOrganizationMember(ctx, carol, fixture.orgID, "alice")
	requireCode(t, err, "organization.admin_required")

	err = fixture.service.RemoveOrganizationMember(ctx, carol, fixture.orgID, carol.UserID)
	if err != nil {
		t.Fatalf("self leave: %v", err)
	}

	if fixture.store.IsMember(domain.OrganizationID(fixture.orgID), domain.UserID(carol.UserID)) {
		t.Fatal("carol must have left")
	}

	_, err = fixture.service.ListOrganizationMembers(ctx, carol, fixture.orgID)
	requireCode(t, err, "organization.not_found")
}

func TestGitHubOrganizationLifecycle(t *testing.T) {
	t.Parallel()

	fixture := newOrganizationFixture(t)
	ctx := t.Context()

	_, err := fixture.service.AdminCreateGitHubOrganization(ctx, fixture.alice, "42")
	requireCode(t, err, "auth.owner_required")

	_, err = fixture.service.AdminCreateGitHubOrganization(ctx, fixture.owner, "7")
	requireCode(t, err, "github_org.not_installed")

	preview, err := fixture.service.AdminPreviewGitHubConversion(ctx, fixture.owner, fixture.orgID)
	if err != nil || preview.OrganizationAdmins != 1 || len(preview.RemovedMembers) != 0 {
		t.Fatalf("preview = %+v %v", preview, err)
	}

	_, err = fixture.service.CreateOrganizationInvitation(ctx, fixture.alice, fixture.orgID, "Eve")
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.service.AdminConvertOrganizationToGitHub(
		ctx, fixture.owner, fixture.orgID, "42", preview.Confirmation,
	)
	requireCode(t, err, "organization.conversion_preview_changed")

	preview, err = fixture.service.AdminPreviewGitHubConversion(ctx, fixture.owner, fixture.orgID)
	if err != nil || preview.UnusedInvitationCount != 1 {
		t.Fatalf("updated preview = %+v %v", preview, err)
	}

	converted, err := fixture.service.AdminConvertOrganizationToGitHub(
		ctx, fixture.owner, fixture.orgID, "42", preview.Confirmation,
	)
	if err != nil || converted.Kind != "github_org" || converted.GitHubOrgID != "42" {
		t.Fatalf("convert = %+v %v", converted, err)
	}

	unused, err := fixture.store.UnusedInvitationIDs(
		ctx,
		domain.OrganizationID(fixture.orgID),
		time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC),
	)
	if err != nil || len(unused) != 0 {
		t.Fatalf("unused invitations = %v %v", unused, err)
	}

	_, err = fixture.service.AdminCreateGitHubOrganization(ctx, fixture.owner, "42")
	requireCode(t, err, "organization.github_org_already_linked")

	installations, err := fixture.service.AdminListGitHubInstallations(ctx, fixture.owner)
	if err != nil || len(installations) != 1 || installations[0].OrganizationID != fixture.orgID {
		t.Fatalf("installations = %+v %v", installations, err)
	}

	// 組織の管理者の役割はなくなり、招待で入った申請者は貸し手だけが外せる（D-80）。
	err = fixture.service.RemoveOrganizationMember(ctx, fixture.alice, fixture.orgID, "alice")
	requireCode(t, err, "auth.owner_required")

	err = fixture.service.RemoveOrganizationMember(ctx, fixture.owner, fixture.orgID, "alice")
	if err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceDomainIsUnique(t *testing.T) {
	t.Parallel()

	fixture := newOrganizationFixture(t)
	ctx := t.Context()
	workspace := app.GoogleAccountsInput{Mode: "workspace", Domain: "example.ac.jp"}

	_, err := fixture.service.AdminUpdateOrganization(ctx, fixture.owner, fixture.orgID,
		app.UpdateOrganizationInput{GoogleAccounts: &workspace, WorkspaceMembersCanCreate: nil})
	if err != nil {
		t.Fatal(err)
	}

	second, err := fixture.service.ApplyOrganization(ctx, fixture.bob, app.ApplyOrganizationInput{
		Name:           "Club",
		Purpose:        "club",
		GoogleAccounts: workspace,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.service.AdminApproveOrganization(
		ctx,
		fixture.owner,
		second.ID,
		workspace,
		false,
	)
	requireCode(t, err, "organization.workspace_domain_already_linked")
}

func TestPendingWorkspaceDomainDoesNotReserveDomain(t *testing.T) {
	t.Parallel()

	fixture := newOrganizationFixture(t)
	workspace := app.GoogleAccountsInput{Mode: "workspace", Domain: "example.ac.jp"}

	_, err := fixture.service.ApplyOrganization(
		t.Context(),
		fixture.bob,
		app.ApplyOrganizationInput{
			Name: "Club", Purpose: "club", GoogleAccounts: workspace,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.service.AdminUpdateOrganization(t.Context(), fixture.owner, fixture.orgID,
		app.UpdateOrganizationInput{GoogleAccounts: &workspace})
	if err != nil {
		t.Fatalf("pending application reserved the domain: %v", err)
	}
}

func TestGitHubNotConnected(t *testing.T) {
	t.Parallel()

	store := identitytest.NewStore()
	deps := &identitytest.Dependencies{}
	service := app.NewManagementService(store, deps, deps, nil)

	_, err := service.AdminListGitHubInstallations(
		t.Context(),
		app.Principal{UserID: "owner", Role: "owner"},
	)

	problem, ok := apperror.As(err)
	if !ok || problem.Kind != apperror.KindUnavailable || !errors.Is(err, problem) {
		t.Fatalf("err = %v", err)
	}
}

func workspaceMemberFixture(t *testing.T) organizationFixture {
	t.Helper()

	fixture := newOrganizationFixture(t)
	organization := fixture.store.Organizations[domain.OrganizationID(fixture.orgID)]

	fixture.store.Users["bob"] = domain.RestoreUser("bob", "Bob", domain.RoleBorrower, nil, 1)
	fixture.store.Organizations[organization.ID()] = domain.RestoreOrganization(
		&domain.OrganizationSnapshot{
			ID:          organization.ID(),
			Kind:        organization.Kind(),
			Name:        organization.Name(),
			Purpose:     organization.Purpose(),
			Status:      organization.Status(),
			ApplicantID: organization.ApplicantID(),
			GoogleAccounts: domain.RestoreGoogleAccounts(
				domain.GoogleAccountsWorkspace,
				"example.jp",
			),
			WorkspaceCanCreate: true,
			Members: append(
				organization.Members(),
				domain.RestoreOrganizationMember("bob", true, []domain.Membership{
					domain.RestoreMembership(
						domain.MembershipRouteWorkspaceDomain,
						organization.CreatedAt(),
					),
				}),
			),
			CreatedAt: organization.CreatedAt(),
			Version:   organization.Version(),
		},
	)

	return fixture
}

func TestWorkspaceAdminLosesAuthorityWhenCreationIsDisabled(t *testing.T) {
	t.Parallel()

	fixture := workspaceMemberFixture(t)
	ctx := t.Context()

	_, err := fixture.service.CreateOrganizationInvitation(ctx, fixture.bob, fixture.orgID, "Carol")
	if err != nil {
		t.Fatal(err)
	}

	allow := false

	_, err = fixture.service.AdminUpdateOrganization(ctx, fixture.owner, fixture.orgID,
		app.UpdateOrganizationInput{WorkspaceMembersCanCreate: &allow})
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.service.CreateOrganizationInvitation(ctx, fixture.bob, fixture.orgID, "Carol")
	requireCode(t, err, "organization.admin_required")

	_, err = fixture.service.UpdateOrganizationMember(ctx, fixture.owner, fixture.orgID, "alice",
		app.UpdateOrganizationMemberInput{OrganizationAdmin: false})
	requireCode(t, err, "organization.last_admin")

	members, err := fixture.service.ListOrganizationMembers(ctx, fixture.bob, fixture.orgID)
	if err != nil {
		t.Fatal(err)
	}

	for _, member := range members {
		if member.UserID == "bob" && member.Active && !member.OrganizationAdmin &&
			member.OrganizationAdminAssigned {
			return
		}
	}

	t.Fatal("revoked administrator should remain assigned without active authority")
}

func TestWorkspaceRemovalDoesNotGrantOrganizationCreation(t *testing.T) {
	t.Parallel()

	fixture := workspaceMemberFixture(t)
	ctx := t.Context()

	err := fixture.service.RemoveOrganizationMember(ctx, fixture.alice, fixture.orgID, "bob")
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.service.ApplyOrganization(ctx, fixture.bob, app.ApplyOrganizationInput{
		Name: "Another lab", Purpose: "Research",
		GoogleAccounts: app.GoogleAccountsInput{Mode: "invited_only", Domain: ""},
	})
	requireCode(t, err, "organization.creation_not_allowed")
}

func TestPendingApplicantCannotBeRemovedAfterLosingCreationEligibility(t *testing.T) {
	t.Parallel()

	fixture := workspaceMemberFixture(t)
	ctx := t.Context()
	input := app.ApplyOrganizationInput{
		Name: "Another lab", Purpose: "Research",
		GoogleAccounts: app.GoogleAccountsInput{Mode: "invited_only", Domain: ""},
	}

	application, err := fixture.service.ApplyOrganization(ctx, fixture.bob, input)
	if err != nil {
		t.Fatal(err)
	}

	allowed := false

	_, err = fixture.service.AdminUpdateOrganization(ctx, fixture.owner, fixture.orgID,
		app.UpdateOrganizationInput{WorkspaceMembersCanCreate: &allowed})
	if err != nil {
		t.Fatal(err)
	}

	err = fixture.service.RemoveOrganizationMember(
		ctx,
		fixture.bob,
		application.ID,
		fixture.bob.UserID,
	)
	requireCode(t, err, "organization.not_approved")

	err = fixture.service.WithdrawOrganizationApplication(ctx, fixture.bob, application.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func TestPendingApplicationWithoutMembershipStillCounts(t *testing.T) {
	t.Parallel()

	fixture := newOrganizationFixture(t)
	ctx := t.Context()
	input := app.ApplyOrganizationInput{
		Name: "Another lab", Purpose: "Research",
		GoogleAccounts: app.GoogleAccountsInput{Mode: "invited_only", Domain: ""},
	}
	fixture.store.Organizations["orphan"] = domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:          "orphan",
		Kind:        domain.OrganizationKindInvitation,
		Status:      domain.OrganizationStatusPending,
		ApplicantID: domain.UserID(fixture.alice.UserID),
		Version:     1,
	})

	_, err := fixture.service.ApplyOrganization(ctx, fixture.alice, input)
	requireCode(t, err, "organization.application_exists")

	err = fixture.service.WithdrawOrganizationApplication(ctx, fixture.alice, "orphan")
	if err != nil {
		t.Fatal(err)
	}
}

// conflictingStore は最初の conflicts 回の transaction を版の競合で失敗させる。
type conflictingStore struct {
	app.ManagementStore

	conflicts int
	calls     int
}

func (s *conflictingStore) Transact(
	ctx context.Context,
	fn func(app.ManagementTransaction) error,
) error {
	s.calls++
	if s.calls <= s.conflicts {
		return domain.ErrVersionConflict
	}

	return s.ManagementStore.Transact(ctx, fn)
}

type auditEvents struct{ events []app.AuditEvent }

func (a *auditEvents) Record(_ context.Context, event *app.AuditEvent) {
	a.events = append(a.events, *event)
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
			service := app.NewManagementService(store, deps, deps, audit).
				WithGitHub(fixture.github, fixture.github)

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
