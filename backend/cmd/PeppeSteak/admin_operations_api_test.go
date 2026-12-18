package main

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
)

const adminOperationsPath = "/admin/operations"

func newAdminOperationAPI(
	t *testing.T,
	store app.AdminStore,
	now time.Time,
) (*apiClient, *adminAudit) {
	t.Helper()

	audit := &adminAudit{}
	queries := app.NewAdminQueries(
		store,
		operationAccess{},
		appclock.Func(func() time.Time { return now }),
		audit,
	)
	server := httpapi.NewServer(httpapi.Handlers{
		Instances:       compute.Handler{},
		AdminOperations: pres.NewAdminHandler(queries),
	})

	return newTestAPI(t, withAPI(server, vmSessions{})), audit
}

func adminOperationRecords(now time.Time) []app.OperationView {
	alice := app.BorrowerData{Kind: appactor.BorrowerKindUser, ID: "alice"}
	team := app.BorrowerData{Kind: appactor.BorrowerKindOrganization, ID: "team"}
	steps := []app.OperationStepView{{Name: "power_on", Status: "succeeded"}}

	return []app.OperationView{
		{
			ID: "alice-start", Kind: "start_instance", TargetType: "instance", TargetID: "vm",
			Borrower: alice, LendingID: "lease-a", RequestedBy: "alice", Status: "succeeded",
			Steps: steps, CreatedAt: now.Add(-3 * time.Second), UpdatedAt: now,
		},
		{
			ID: "team-start", Kind: "start_instance", TargetType: "instance", TargetID: "vm2",
			Borrower: team, LendingID: "lease-b", RequestedBy: "bob", Status: "pending",
			Steps: steps, CreatedAt: now.Add(-2 * time.Second), UpdatedAt: now,
		},
		{
			ID: "expiry", Kind: "terminate_lending", TargetType: "lending", TargetID: "lease-a",
			Borrower: alice, LendingID: "lease-a", RequestedBy: "", Status: "pending",
			Steps: steps, CreatedAt: now.Add(-time.Second), UpdatedAt: now,
		},
	}
}

func adminOperationIDs(t *testing.T, res response) []string {
	t.Helper()

	if res.status != http.StatusOK {
		t.Fatalf("list: %d %s", res.status, res.body)
	}

	var list openapi.OperationList

	res.json(t, &list)

	ids := make([]string, 0, len(list.Items))
	for index := range list.Items {
		ids = append(ids, list.Items[index].Id)
	}

	return ids
}

func TestAdminOperationsListsEveryBorrowerAndWorker(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	api, _ := newAdminOperationAPI(t, operationInventory{records: adminOperationRecords(now)}, now)

	res := api.as("owner", http.MethodGet, adminOperationsPath, nil)

	got := adminOperationIDs(t, res)
	if !slices.Equal(got, []string{"expiry", "team-start", "alice-start"}) {
		t.Fatalf("unexpected order: %v", got)
	}

	if !strings.Contains(string(res.body), `"requestedBy":null`) {
		t.Fatalf("worker operation must have null requestedBy: %s", res.body)
	}

	var list openapi.OperationList

	res.json(t, &list)

	if list.Items[0].Kind != openapi.TerminateLending || list.Items[0].RequestedBy != nil {
		t.Fatalf("unexpected worker operation: %s", res.body)
	}
}

func TestAdminOperationsFilters(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	api, _ := newAdminOperationAPI(t, operationInventory{records: adminOperationRecords(now)}, now)

	cases := map[string][]string{
		"?lendingId=lease-a":                                    {"expiry", "alice-start"},
		"?status=pending":                                       {"expiry", "team-start"},
		"?kind=start_instance":                                  {"team-start", "alice-start"},
		"?lendingId=lease-a&status=pending":                     {"expiry"},
		"?lendingId=lease-a&status=pending&kind=start_instance": {},
		"?lendingId=none":                                       {},
	}

	for query, want := range cases {
		res := api.as("owner", http.MethodGet, adminOperationsPath+query, nil)

		got := adminOperationIDs(t, res)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", query, got, want)
		}
	}
}

func TestAdminOperationsRejections(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	api, audit := newAdminOperationAPI(
		t,
		operationInventory{records: adminOperationRecords(now)},
		now,
	)

	res := api.as("alice", http.MethodGet, adminOperationsPath, nil)
	assertProblem(t, res, http.StatusForbidden, "auth.owner_required")

	res = api.raw(http.MethodGet, "/api/v1"+adminOperationsPath, nil, nil)
	assertProblem(t, res, http.StatusUnauthorized, "auth.unauthenticated")

	for _, query := range []string{"?status=bogus", "?kind=bogus"} {
		res = api.as("owner", http.MethodGet, adminOperationsPath+query, nil)
		assertProblem(t, res, http.StatusBadRequest, "request.malformed")
	}

	// Authorization comes before filter validation.
	res = api.as("alice", http.MethodGet, adminOperationsPath+"?status=bogus", nil)
	assertProblem(t, res, http.StatusForbidden, "auth.owner_required")

	if got := audit.actions(); len(got) != 2 ||
		got[0] != "authorization.denied/auth.owner_required" {
		t.Fatalf("denials must be audited: %v", got)
	}
}

func TestAdminOperationsWithoutSharedStoreIsNotImplemented(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	api, _ := newAdminOperationAPI(t, app.UnavailableOperations{}, now)

	res := api.as("owner", http.MethodGet, adminOperationsPath, nil)
	assertProblem(t, res, http.StatusNotImplemented, "api.not_implemented")

	res = api.as("alice", http.MethodGet, adminOperationsPath, nil)
	assertProblem(t, res, http.StatusForbidden, "auth.owner_required")
}

func assertProblem(t *testing.T, res response, status int, code string) {
	t.Helper()

	var got problem

	res.json(t, &got)

	if res.status != status || got.Code != code {
		t.Fatalf("got %d %s, want %d %s", res.status, res.body, status, code)
	}
}
