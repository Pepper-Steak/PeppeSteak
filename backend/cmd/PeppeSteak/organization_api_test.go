package main

import (
	"net/http"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const organizationApplication = `{"name":"Lab","purpose":"lab computing","googleAccounts":{"mode":"invited_only"}}`

type organizationAPI struct {
	client *apiClient
	owner  string
	alice  string
	bob    string
}

func newOrganizationAPI(t *testing.T) organizationAPI {
	t.Helper()

	client := newAPIClient(t)

	return organizationAPI{
		client: client,
		owner:  client.login("dev-owner"),
		alice:  client.login("dev-alice"),
		bob:    client.login("dev-bob"),
	}
}

func (o organizationAPI) request(session, method, path, body string) response {
	o.client.t.Helper()

	var payload []byte
	if body != "" {
		payload = []byte(body)
	}

	return o.client.raw(method, "/api/v1"+path, payload, map[string]string{
		"Cookie":         "__Host-session=" + session,
		"Origin":         testOrigin,
		"Sec-Fetch-Site": "same-origin",
		"Content-Type":   "application/json",
	})
}

func (o organizationAPI) apply(t *testing.T) openapi.Organization {
	t.Helper()

	res := o.request(o.alice, http.MethodPost, "/organizations", organizationApplication)
	if res.status != http.StatusCreated {
		t.Fatalf("apply = %d %s", res.status, res.body)
	}

	var organization openapi.Organization

	res.json(t, &organization)

	if organization.Status != openapi.OrganizationStatusPending || organization.MemberCount != 1 ||
		organization.ApplicantId == nil || *organization.ApplicantId != "dev-alice" {
		t.Fatalf("organization = %+v", organization)
	}

	return organization
}

func (o organizationAPI) approve(t *testing.T, id string) {
	t.Helper()

	res := o.request(o.owner, http.MethodPost, "/admin/organizations/"+id+"/approve",
		`{"googleAccounts":{"mode":"invited_only"},"workspaceMembersCanCreateOrganizations":false}`)
	if res.status != http.StatusOK {
		t.Fatalf("approve = %d %s", res.status, res.body)
	}
}

func (o organizationAPI) me(t *testing.T, session string) openapi.Me {
	t.Helper()

	res := o.request(session, http.MethodGet, "/me", "")
	if res.status != http.StatusOK {
		t.Fatalf("me = %d %s", res.status, res.body)
	}

	var me openapi.Me

	res.json(t, &me)

	return me
}

func TestOrganizationApplicationApprovalAndLending(t *testing.T) {
	t.Parallel()

	api := newOrganizationAPI(t)
	organization := api.apply(t)
	path := "/organizations/" + organization.Id

	duplicate := api.request(api.alice, http.MethodPost, "/organizations", organizationApplication)
	requireProblem(t, duplicate, http.StatusConflict, "organization.application_exists")

	hidden := api.request(api.bob, http.MethodGet, path, "")
	requireProblem(t, hidden, http.StatusNotFound, "organization.not_found")

	// 承認の前は貸出を付けられず、借り手にも出ない（D-79）。
	lending := `{"borrower":{"kind":"organization","id":"` + organization.Id + `"},` +
		`"expiresAt":"2030-01-02T00:00:00Z",` +
		`"limits":{"cpuCores":2,"memoryMiB":2048,"storageGiB":20,"instanceCount":2,"publicNameCount":0}}`
	early := api.request(api.owner, http.MethodPost, "/admin/lendings", lending)
	requireProblem(t, early, http.StatusNotFound, "borrower.not_found")

	if me := api.me(t, api.alice); len(me.Borrowers) != 1 {
		t.Fatalf("pending organization must not be a borrower: %+v", me.Borrowers)
	}

	invite := api.request(api.alice, http.MethodPost, path+"/invitations", `{"displayName":"Bob"}`)
	requireProblem(t, invite, http.StatusConflict, "organization.not_approved")

	api.approve(t, organization.Id)

	created := api.request(api.owner, http.MethodPost, "/admin/lendings", lending)
	if created.status != http.StatusCreated {
		t.Fatalf("lending = %d %s", created.status, created.body)
	}

	me := api.me(t, api.alice)
	if len(me.Borrowers) != 2 || me.Borrowers[1].Id != organization.Id ||
		!me.Borrowers[1].OrganizationAdmin || !me.CanCreateOrganization {
		t.Fatalf("me = %+v", me)
	}

	borrowerLending := api.request(
		api.alice,
		http.MethodGet,
		"/borrowers/"+organization.Id+"/lending",
		"",
	)
	if borrowerLending.status != http.StatusOK {
		t.Fatalf("member lending = %d %s", borrowerLending.status, borrowerLending.body)
	}

	outsider := api.request(api.bob, http.MethodGet, "/borrowers/"+organization.Id+"/lending", "")
	requireProblem(t, outsider, http.StatusNotFound, "borrower.not_found")

	again := api.request(
		api.owner,
		http.MethodPost,
		"/admin/organizations/"+organization.Id+"/approve",
		`{"googleAccounts":{"mode":"invited_only"},"workspaceMembersCanCreateOrganizations":false}`,
	)
	requireProblem(t, again, http.StatusConflict, "organization.already_approved")

	withdraw := api.request(api.alice, http.MethodDelete, path, "")
	requireProblem(t, withdraw, http.StatusConflict, "organization.already_approved")
}

func TestOrganizationInvitationAndMembers(t *testing.T) {
	t.Parallel()

	api := newOrganizationAPI(t)
	organization := api.apply(t)
	path := "/organizations/" + organization.Id
	api.approve(t, organization.Id)

	issued := api.request(
		api.alice,
		http.MethodPost,
		path+"/invitations",
		`{"displayName":"Carol"}`,
	)
	if issued.status != http.StatusCreated {
		t.Fatalf("invite = %d %s", issued.status, issued.body)
	}

	var invitation openapi.OrganizationInvitation

	issued.json(t, &invitation)

	if invitation.UserId == "" || len(invitation.Invitation.Token) < 32 {
		t.Fatalf("invitation = %s", issued.body)
	}

	members := api.request(api.alice, http.MethodGet, path+"/members", "")
	if members.status != http.StatusOK {
		t.Fatalf("members = %d %s", members.status, members.body)
	}

	var list openapi.OrganizationMemberList

	members.json(t, &list)

	if len(list.Items) != 1 || !list.Items[0].OrganizationAdmin ||
		list.Items[0].Memberships[0].Route != openapi.MembershipRouteInvitation ||
		list.Items[0].Memberships[0].VerifiedAt != nil {
		t.Fatalf("members = %s", members.body)
	}

	lastAdmin := api.request(api.alice, http.MethodPatch, path+"/members/dev-alice",
		`{"organizationAdmin":false}`)
	requireProblem(t, lastAdmin, http.StatusConflict, "organization.last_admin")

	leave := api.request(api.alice, http.MethodDelete, path+"/members/dev-alice", "")
	requireProblem(t, leave, http.StatusConflict, "organization.last_admin")

	missing := api.request(api.owner, http.MethodDelete, path+"/members/dev-bob", "")
	requireProblem(t, missing, http.StatusNotFound, "organization_member.not_found")

	ownerView := api.request(api.owner, http.MethodGet, path+"/members", "")
	if ownerView.status != http.StatusOK {
		t.Fatalf("owner members = %d %s", ownerView.status, ownerView.body)
	}
}

func TestOrganizationRejectionAndWithdrawal(t *testing.T) {
	t.Parallel()

	api := newOrganizationAPI(t)
	organization := api.apply(t)
	path := "/organizations/" + organization.Id

	ownerWithdraw := api.request(api.owner, http.MethodDelete, path, "")
	requireProblem(t, ownerWithdraw, http.StatusForbidden, "organization.applicant_required")

	withdrawn := api.request(api.alice, http.MethodDelete, path, "")
	if withdrawn.status != http.StatusNoContent {
		t.Fatalf("withdraw = %d %s", withdrawn.status, withdrawn.body)
	}

	gone := api.request(api.alice, http.MethodGet, path, "")
	requireProblem(t, gone, http.StatusNotFound, "organization.not_found")

	second := api.apply(t)

	rejectedByBorrower := api.request(api.alice, http.MethodPost,
		"/admin/organizations/"+second.Id+"/reject", "")
	requireProblem(t, rejectedByBorrower, http.StatusForbidden, "auth.owner_required")

	rejected := api.request(
		api.owner,
		http.MethodPost,
		"/admin/organizations/"+second.Id+"/reject",
		"",
	)
	if rejected.status != http.StatusNoContent {
		t.Fatalf("reject = %d %s", rejected.status, rejected.body)
	}

	list := api.request(api.owner, http.MethodGet, "/admin/organizations", "")
	if list.status != http.StatusOK || string(list.body) != "{\"items\":[]}\n" {
		t.Fatalf("list = %d %q", list.status, list.body)
	}
}

func TestOrganizationRequestValidation(t *testing.T) {
	t.Parallel()

	api := newOrganizationAPI(t)

	ownerApply := api.request(api.owner, http.MethodPost, "/organizations", organizationApplication)
	requireProblem(t, ownerApply, http.StatusForbidden, "organization.creation_not_allowed")

	noDomain := api.request(api.alice, http.MethodPost, "/organizations",
		`{"name":"Lab","purpose":"research","googleAccounts":{"mode":"workspace"}}`)
	requireProblem(
		t,
		noDomain,
		http.StatusUnprocessableEntity,
		"organization.invalid_google_accounts",
	)

	invalidPurpose := api.request(api.alice, http.MethodPost, "/organizations",
		`{"name":"Lab","purpose":"   ","googleAccounts":{"mode":"invited_only"}}`)

	problem := requireProblem(
		t,
		invalidPurpose,
		http.StatusUnprocessableEntity,
		"organization.invalid",
	)
	if len(problem.Errors) != 1 || problem.Errors[0].Field != "purpose" {
		t.Fatalf("invalid purpose fields = %+v", problem.Errors)
	}

	organization := api.apply(t)

	borrowerList := api.request(api.alice, http.MethodGet, "/admin/organizations", "")
	requireProblem(t, borrowerList, http.StatusForbidden, "auth.owner_required")

	approve := api.request(
		api.owner,
		http.MethodPost,
		"/admin/organizations/"+organization.Id+"/approve",
		`{"googleAccounts":{"mode":"workspace","domain":"example.ac.jp"},"workspaceMembersCanCreateOrganizations":true}`,
	)
	if approve.status != http.StatusOK {
		t.Fatalf("approve = %d %s", approve.status, approve.body)
	}

	installations := api.request(api.owner, http.MethodGet, "/admin/github-installations", "")
	requireProblem(t, installations, http.StatusNotImplemented, "github.not_connected")

	unauthenticated := api.client.raw(http.MethodGet, "/api/v1/organizations", nil, nil)
	if unauthenticated.status != http.StatusUnauthorized {
		t.Fatalf("unauthenticated = %d", unauthenticated.status)
	}
}

func TestOrganizationAuthorizationFailures(t *testing.T) {
	t.Parallel()

	api := newOrganizationAPI(t)
	pending := api.apply(t)
	path := "/organizations/" + pending.Id

	unapprovedInvitation := api.request(
		api.alice,
		http.MethodPost,
		path+"/invitations",
		`{"displayName":"Carol"}`,
	)
	requireProblem(t, unapprovedInvitation, http.StatusConflict, "organization.not_approved")
	api.approve(t, pending.Id)

	_, err := api.client.db.ExecContext(
		t.Context(),
		`INSERT INTO identity_organization_memberships
		(id, organization_id, user_id, route, admin, verified_at, position)
		VALUES (?, ?, ?, ?, ?, NULL, ?)`,
		"test-bob-membership", pending.Id, "dev-bob", "invitation", false, 1,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = api.client.db.ExecContext(
		t.Context(),
		`INSERT INTO identity_users (id, display_name, role, version) VALUES (?, ?, ?, ?)`,
		"dev-charlie", "Charlie", "borrower", 1,
	)
	if err != nil {
		t.Fatal(err)
	}

	charlie := api.client.login("dev-charlie")

	for _, test := range []struct {
		name, session, method, path, body string
		status                            int
		code                              string
	}{
		{
			name: "non-admin invitation", session: api.bob, method: http.MethodPost,
			path: path + "/invitations", body: `{"displayName":"Dave"}`,
			status: http.StatusForbidden, code: "organization.admin_required",
		},
		{
			name: "non-admin promotion", session: api.bob, method: http.MethodPatch,
			path: path + "/members/dev-bob", body: `{"organizationAdmin":true}`,
			status: http.StatusForbidden, code: "organization.admin_required",
		},
		{
			name: "non-admin GitHub lookup", session: api.bob, method: http.MethodGet,
			path: path + "/github-users/octocat", status: http.StatusForbidden,
			code: "organization.admin_required",
		},
		{
			name: "outsider invitation", session: charlie, method: http.MethodPost,
			path: path + "/invitations", body: `{"displayName":"Dave"}`,
			status: http.StatusNotFound, code: "organization.not_found",
		},
		{
			name: "outsider member update", session: charlie, method: http.MethodPatch,
			path: path + "/members/dev-alice", body: `{"organizationAdmin":true}`,
			status: http.StatusNotFound, code: "organization.not_found",
		},
		{
			name: "outsider member removal", session: charlie, method: http.MethodDelete,
			path: path + "/members/dev-alice", status: http.StatusNotFound,
			code: "organization.not_found",
		},
		{
			name: "outsider member list", session: charlie, method: http.MethodGet,
			path: path + "/members", status: http.StatusNotFound,
			code: "organization.not_found",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			result := api.request(test.session, test.method, test.path, test.body)
			requireProblem(t, result, test.status, test.code)
		})
	}
}
