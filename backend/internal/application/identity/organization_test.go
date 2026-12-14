package identity_test

import (
	"context"
	"fmt"
	"testing"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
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

	if login == "rate-limited" {
		return app.GitHubAccount{}, fmt.Errorf("github status 429: %w", app.ErrGitHubUnavailable)
	}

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
	organizations *app.OrganizationService
	members       *app.OrganizationMemberService
	admin         *app.OrganizationAdminService
	store         *identitytest.Store
	github        *fakeGitHub
	owner         appactor.Principal
	alice         appactor.Principal
	bob           appactor.Principal
	orgID         string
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
	organizations := app.NewOrganizationService(store, deps, deps, nil)
	members := app.NewOrganizationMemberService(store, deps, deps, nil, github)
	admin := app.NewOrganizationAdminService(store, deps, deps, nil, github)

	fixture := organizationFixture{
		organizations: organizations,
		members:       members,
		admin:         admin,
		store:         store,
		github:        github,
		owner:         appactor.Principal{UserID: "owner", Role: "owner"},
		alice:         appactor.Principal{UserID: "alice", Role: "borrower"},
		bob:           appactor.Principal{UserID: "bob", Role: "borrower"},
		orgID:         "",
	}

	view, err := organizations.ApplyOrganization(
		t.Context(),
		fixture.alice,
		app.ApplyOrganizationInput{
			Name:           "Lab",
			Purpose:        "research",
			GoogleAccounts: app.GoogleAccountsInput{Mode: "invited_only", Domain: ""},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	fixture.orgID = view.ID

	_, err = admin.AdminApproveOrganization(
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

func TestWorkspaceDomainIsUnique(t *testing.T) {
	t.Parallel()

	fixture := newOrganizationFixture(t)
	ctx := t.Context()
	workspace := app.GoogleAccountsInput{Mode: "workspace", Domain: "example.ac.jp"}

	_, err := fixture.admin.AdminUpdateOrganization(ctx, fixture.owner, fixture.orgID,
		app.UpdateOrganizationInput{GoogleAccounts: &workspace, WorkspaceMembersCanCreate: nil})
	if err != nil {
		t.Fatal(err)
	}

	second, err := fixture.organizations.ApplyOrganization(
		ctx,
		fixture.bob,
		app.ApplyOrganizationInput{
			Name:           "Club",
			Purpose:        "club",
			GoogleAccounts: workspace,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.admin.AdminApproveOrganization(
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

	_, err := fixture.organizations.ApplyOrganization(
		t.Context(),
		fixture.bob,
		app.ApplyOrganizationInput{
			Name: "Club", Purpose: "club", GoogleAccounts: workspace,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.admin.AdminUpdateOrganization(t.Context(), fixture.owner, fixture.orgID,
		app.UpdateOrganizationInput{GoogleAccounts: &workspace})
	if err != nil {
		t.Fatalf("pending application reserved the domain: %v", err)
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

	_, err := fixture.members.CreateOrganizationInvitation(ctx, fixture.bob, fixture.orgID, "Carol")
	if err != nil {
		t.Fatal(err)
	}

	allow := false

	_, err = fixture.admin.AdminUpdateOrganization(ctx, fixture.owner, fixture.orgID,
		app.UpdateOrganizationInput{WorkspaceMembersCanCreate: &allow})
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.members.CreateOrganizationInvitation(ctx, fixture.bob, fixture.orgID, "Carol")
	requireCode(t, err, "organization.admin_required")

	_, err = fixture.members.UpdateOrganizationMember(ctx, fixture.owner, fixture.orgID, "alice",
		app.UpdateOrganizationMemberInput{OrganizationAdmin: false})
	requireCode(t, err, "organization.last_admin")

	members, err := fixture.members.ListOrganizationMembers(ctx, fixture.bob, fixture.orgID)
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

	err := fixture.members.RemoveOrganizationMember(ctx, fixture.alice, fixture.orgID, "bob")
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.organizations.ApplyOrganization(ctx, fixture.bob, app.ApplyOrganizationInput{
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

	application, err := fixture.organizations.ApplyOrganization(ctx, fixture.bob, input)
	if err != nil {
		t.Fatal(err)
	}

	allowed := false

	_, err = fixture.admin.AdminUpdateOrganization(ctx, fixture.owner, fixture.orgID,
		app.UpdateOrganizationInput{WorkspaceMembersCanCreate: &allowed})
	if err != nil {
		t.Fatal(err)
	}

	err = fixture.members.RemoveOrganizationMember(
		ctx,
		fixture.bob,
		application.ID,
		fixture.bob.UserID,
	)
	requireCode(t, err, "organization.not_approved")

	err = fixture.organizations.WithdrawOrganizationApplication(ctx, fixture.bob, application.ID)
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

	_, err := fixture.organizations.ApplyOrganization(ctx, fixture.alice, input)
	requireCode(t, err, "organization.application_exists")

	err = fixture.organizations.WithdrawOrganizationApplication(ctx, fixture.alice, "orphan")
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

type auditEvents struct{ events []appaudit.Event }

func (a *auditEvents) Record(_ context.Context, event *appaudit.Event) {
	a.events = append(a.events, *event)
}

func TestApplyOrganizationAuditsCreatedOrganization(t *testing.T) {
	t.Parallel()

	store := identitytest.NewStore()
	store.Users["alice"] = domain.RestoreUser("alice", "Alice", domain.RoleBorrower, nil, 1).
		WithPersonalInvitation()
	recorder := &managementAuditRecorder{}
	deps := &identitytest.Dependencies{}
	organizations := app.NewOrganizationService(store, deps, deps, recorder)

	view, err := organizations.ApplyOrganization(
		t.Context(),
		appactor.Principal{UserID: "alice", Role: "borrower"},
		app.ApplyOrganizationInput{
			Name:           "Lab",
			Purpose:        "research",
			GoogleAccounts: app.GoogleAccountsInput{Mode: "invited_only", Domain: ""},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(recorder.events) != 1 || recorder.events[0].Action != "organization.apply" ||
		recorder.events[0].Target != view.ID || view.ID == "" {
		t.Fatalf("audit = %+v, organization = %s", recorder.events, view.ID)
	}
}

func TestOrganizationErrorsDoNotExposeDomainText(t *testing.T) {
	t.Parallel()

	fixture := newOrganizationFixture(t)

	_, err := fixture.organizations.ApplyOrganization(
		t.Context(),
		fixture.bob,
		app.ApplyOrganizationInput{
			Name:           "",
			Purpose:        "research",
			GoogleAccounts: app.GoogleAccountsInput{Mode: "invited_only", Domain: ""},
		},
	)

	problem, ok := apperror.As(err)
	if !ok || problem.Code != "organization.invalid" || problem.Field != "name" ||
		problem.Message == domain.ErrInvalidOrganizationName.Error() {
		t.Fatalf("problem = %+v", problem)
	}
}

// conflictAfterCallbackStore は conflictAt の番号の transaction を、callback を実行した後に
// 版の競合で取り消す。読み直しで結果が重ならないことを確かめる。
type conflictAfterCallbackStore struct {
	app.ManagementStore

	conflictAt map[int]bool
	calls      int
}

func (s *conflictAfterCallbackStore) Transact(
	ctx context.Context,
	fn func(app.ManagementTransaction) error,
) error {
	s.calls++
	if !s.conflictAt[s.calls] {
		return s.ManagementStore.Transact(ctx, fn)
	}

	return s.ManagementStore.Transact(ctx, func(tx app.ManagementTransaction) error {
		err := fn(tx)
		if err != nil {
			return err
		}

		return domain.ErrVersionConflict
	})
}

func TestOrganizationListsDoNotRepeatAfterRetry(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name       string
		conflictAt int
		list       func(t *testing.T, fixture *organizationFixture, store app.ManagementStore) int
	}{
		{name: "borrower organizations", conflictAt: 1, list: listBorrowerOrganizations},
		{name: "lender organizations", conflictAt: 1, list: listLenderOrganizations},
		// 1回目は貸し手の確認、2回目が一覧の transaction。
		{name: "github installations", conflictAt: 2, list: listGitHubInstallations},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newOrganizationFixture(t)
			store := &conflictAfterCallbackStore{
				ManagementStore: fixture.store,
				conflictAt:      map[int]bool{test.conflictAt: true},
				calls:           0,
			}

			got := test.list(t, &fixture, store)
			if got != 1 || store.calls != test.conflictAt+1 {
				t.Fatalf("items = %d after %d transactions, want 1 after a retry", got, store.calls)
			}
		})
	}
}

func listBorrowerOrganizations(
	t *testing.T,
	fixture *organizationFixture,
	store app.ManagementStore,
) int {
	t.Helper()

	deps := &identitytest.Dependencies{}

	views, err := app.NewOrganizationService(store, deps, deps, nil).
		ListOrganizations(t.Context(), fixture.alice)
	if err != nil {
		t.Fatal(err)
	}

	return len(views)
}

func listLenderOrganizations(
	t *testing.T,
	fixture *organizationFixture,
	store app.ManagementStore,
) int {
	t.Helper()

	deps := &identitytest.Dependencies{}

	views, err := app.NewOrganizationAdminService(store, deps, deps, nil, fixture.github).
		AdminListOrganizations(t.Context(), fixture.owner)
	if err != nil {
		t.Fatal(err)
	}

	return len(views)
}

func listGitHubInstallations(
	t *testing.T,
	fixture *organizationFixture,
	store app.ManagementStore,
) int {
	t.Helper()

	deps := &identitytest.Dependencies{}

	views, err := app.NewOrganizationAdminService(store, deps, deps, nil, fixture.github).
		AdminListGitHubInstallations(t.Context(), fixture.owner)
	if err != nil {
		t.Fatal(err)
	}

	return len(views)
}
