package main

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
)

var errOperationRead = errors.New("database connection lost")

type operationInventory struct {
	records []app.OperationView
	err     error
}

func (inventory operationInventory) FindOperationRecord(
	_ context.Context,
	id string,
) (app.OperationView, bool, error) {
	for index := range inventory.records {
		view := &inventory.records[index]
		if view.ID == id {
			return *view, true, inventory.err
		}
	}

	return app.OperationView{}, false, inventory.err
}

func (inventory operationInventory) ListOperations(
	_ context.Context,
	borrower app.BorrowerData,
) ([]app.OperationView, error) {
	// Deliberately only filter the string ID to exercise the query's kind check.
	var matches []app.OperationView

	for index := range inventory.records {
		view := &inventory.records[index]
		if view.Borrower.ID == borrower.ID {
			matches = append(matches, *view)
		}
	}

	return matches, inventory.err
}

// ListAllOperations deliberately ignores the filter: the use case must not rely on the store.
func (inventory operationInventory) ListAllOperations(
	_ context.Context,
	_ app.OperationFilter,
) ([]app.OperationView, error) {
	return slices.Clone(inventory.records), inventory.err
}

type operationAccess struct {
	membershipUntil time.Time
	err             error
}

func (access operationAccess) IsLender(_ context.Context, caller appactor.Principal) (bool, error) {
	return caller.UserID == "owner", access.err
}

func (access operationAccess) ActingBorrower(
	_ context.Context,
	userID, borrowerID string,
	now time.Time,
) (appactor.BorrowerReference, error) {
	if access.err != nil {
		return appactor.BorrowerReference{}, access.err
	}

	if userID == borrowerID {
		return appactor.BorrowerReference{UserID: userID}, nil
	}

	if userID == "alice" && borrowerID == "team" && now.Before(access.membershipUntil) {
		return appactor.BorrowerReference{OrganizationID: borrowerID}, nil
	}

	return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
}

func newOperationAPI(
	t *testing.T,
	store app.Store,
	access operationAccess,
	now time.Time,
) *apiClient {
	t.Helper()

	return newOperationHTTP(t, store, nil, access, func() time.Time { return now })
}

func newOperationHTTP(
	t *testing.T,
	store app.Store,
	retryStore app.RetryStore,
	access operationAccess,
	now func() time.Time,
) *apiClient {
	t.Helper()

	queries := app.NewQueries(store, access, appclock.Func(now))
	retrier := app.NewRetrier(retryStore, access, appclock.Func(now))
	server := httpapi.NewServer(
		httpapi.Handlers{
			Instances:        compute.Handler{},
			OperationQueries: pres.NewHandler(queries, retrier),
		},
	)

	return newTestAPI(t, withAPI(server, vmSessions{}))
}

func TestOperationHistoryPreservesProgress(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	borrower := app.BorrowerData{Kind: appactor.BorrowerKindUser, ID: "alice"}
	history := operationHistory(borrower, now)
	api := newOperationAPI(t, operationInventory{records: history}, operationAccess{}, now)

	res := api.as("alice", http.MethodGet, "/borrowers/alice/operations", nil)
	if res.status != http.StatusOK {
		t.Fatalf("list: %d %s", res.status, res.body)
	}

	var list openapi.OperationList

	res.json(t, &list)
	ids := make([]string, 0, len(list.Items))

	for _, item := range list.Items {
		ids = append(ids, item.Id)
	}

	if !slices.Equal(
		ids,
		[]string{"canceled", "stopped", "waiting", "running", "started", "deletion"},
	) {
		t.Fatalf("unexpected history order: %v", ids)
	}

	for index := range history {
		res = api.as("alice", http.MethodGet, "/operations/"+history[index].ID, nil)
		assertOperationProgress(t, res, &history[index])
	}
}

func operationHistory(borrower app.BorrowerData, now time.Time) []app.OperationView {
	publicationSteps := []app.OperationStepView{
		{Name: "allow_port", Status: "succeeded"},
		{Name: "create_dns_record", Status: "succeeded"},
		{Name: "apply_route", Status: "running"},
		{Name: "await_certificate", Status: "pending"},
	}
	records := []app.OperationView{
		{
			ID:         "running",
			Kind:       "create_endpoint",
			TargetType: "endpoint",
			TargetID:   "web",
			Status:     "running",
			Steps:      publicationSteps,
			CreatedAt:  now.Add(-3 * time.Second),
		},
		{
			ID:         "deletion",
			Kind:       "delete_instance",
			TargetType: "instance",
			TargetID:   "vm",
			Status:     "pending",
			CreatedAt:  now.Add(-5 * time.Second),
		},
		{
			ID:         "started",
			Kind:       "start_instance",
			TargetType: "instance",
			TargetID:   "vm",
			Status:     "succeeded",
			Steps: []app.OperationStepView{
				{Name: "power_on", Status: "succeeded"},
			},
			CreatedAt: now.Add(-4 * time.Second),
		},
		{
			ID:         "stopped",
			Kind:       "stop_instance",
			TargetType: "instance",
			TargetID:   "vm",
			Status:     "failed",
			Steps:      []app.OperationStepView{{Name: "power_off", Status: "failed"}},
			Failure: &app.OperationFailureView{
				Step: "power_off",
				Code: "compute_host.unreachable",
			},
			CreatedAt: now.Add(-time.Second),
		},
		{
			ID:         "waiting",
			Kind:       "create_endpoint",
			TargetType: "endpoint",
			TargetID:   "old-web",
			Status:     "waiting_for_input",
			Steps: []app.OperationStepView{
				{Name: "allow_port", Status: "succeeded"},
				{Name: "create_dns_record", Status: "succeeded"},
				{Name: "apply_route", Status: "succeeded"},
				{Name: "await_certificate", Status: "failed"},
			},
			Failure: &app.OperationFailureView{
				Step: "await_certificate",
				Code: "publication.certificate_unavailable",
			},
			CreatedAt: now.Add(-2 * time.Second),
		},
		{
			ID:         "canceled",
			Kind:       "terminate_lending",
			TargetType: "lending",
			TargetID:   "lease",
			Status:     "canceled",
			Steps: []app.OperationStepView{
				{Name: "remove_routes", Status: "failed"},
				{Name: "delete_dns_records", Status: "pending"},
				{Name: "block_bastion", Status: "pending"},
				{Name: "power_off_instances", Status: "pending"},
				{Name: "start_cooldown", Status: "pending"},
			},
			Failure:   &app.OperationFailureView{Step: "remove_routes", Code: "operation.canceled"},
			CreatedAt: now,
		},
	}

	for index := range records {
		records[index].Borrower = borrower
		records[index].LendingID = "lease"
		records[index].RequestedBy = "owner"
		records[index].UpdatedAt = now.Add(time.Second)
	}

	records[len(records)-1].RequestedBy = ""

	return records
}

func assertOperationProgress(t *testing.T, res response, want *app.OperationView) {
	t.Helper()

	if res.status != http.StatusOK {
		t.Fatalf("detail: %d %s", res.status, res.body)
	}

	var operation openapi.Operation

	res.json(t, &operation)

	if operation.Id != want.ID || string(operation.Kind) != want.Kind ||
		operation.Target.Id != want.TargetID || string(operation.Target.Type) != want.TargetType ||
		operation.Borrower.Id != want.Borrower.ID || string(operation.Borrower.Kind) != want.Borrower.Kind ||
		operation.LendingId != want.LendingID || string(operation.Status) != want.Status ||
		!operation.CreatedAt.Equal(want.CreatedAt) || !operation.UpdatedAt.Equal(want.UpdatedAt) ||
		operation.Steps == nil || len(operation.Steps) != len(want.Steps) {
		t.Fatalf("unexpected progress for %q: %s", want.ID, res.body)
	}

	for index, step := range want.Steps {
		if string(operation.Steps[index].Name) != step.Name ||
			string(operation.Steps[index].Status) != step.Status {
			t.Fatalf("unexpected steps: %s", res.body)
		}
	}

	if want.Failure == nil {
		if !strings.Contains(string(res.body), `"failure":null`) {
			t.Fatalf("missing nullable failure: %s", res.body)
		}
	} else if operation.Failure == nil || operation.Failure.Code != want.Failure.Code ||
		string(operation.Failure.Step) != want.Failure.Step {
		t.Fatalf("unexpected failure: %s", res.body)
	}

	if want.RequestedBy == "" {
		if !strings.Contains(string(res.body), `"requestedBy":null`) {
			t.Fatalf("missing nullable requester: %s", res.body)
		}
	} else if operation.RequestedBy == nil || *operation.RequestedBy != want.RequestedBy {
		t.Fatalf("unexpected requester: %s", res.body)
	}
}

func TestOperationHistoryAuthorization(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	organization := app.BorrowerData{Kind: appactor.BorrowerKindOrganization, ID: "team"}
	team := operationHistory(organization, now)[0]
	collision := team
	collision.ID = "same-text"
	collision.Borrower.ID = "alice"
	store := operationInventory{records: []app.OperationView{team, collision}}
	api := newOperationAPI(t, store, operationAccess{membershipUntil: now.Add(time.Minute)}, now)

	for _, user := range []string{"alice", "owner"} {
		t.Run(user, func(t *testing.T) {
			t.Parallel()
			assertOperationProgress(
				t,
				api.as(user, http.MethodGet, "/operations/running", nil),
				&team,
			)
		})
	}

	list := api.as("alice", http.MethodGet, "/borrowers/team/operations", nil)
	if list.status != http.StatusOK || !strings.Contains(string(list.body), `"id":"running"`) {
		t.Fatalf("organization list = %d %s", list.status, list.body)
	}

	empty := api.as("alice", http.MethodGet, "/borrowers/alice/operations", nil)
	if empty.status != http.StatusOK || strings.TrimSpace(string(empty.body)) != `{"items":[]}` {
		t.Fatalf("list for personal scope = %d %s", empty.status, empty.body)
	}

	for _, testCase := range []struct {
		name, user, path, code string
		status                 int
	}{
		{"unauthenticated borrower list", "", "/borrowers/team/operations", "auth.unauthenticated", 401},
		{"unauthenticated running list", "", "/operations/running", "auth.unauthenticated", 401},
		{"hidden team from bob", "bob", "/borrowers/team/operations", "borrower.not_found", 404},
		{"hidden team from owner", "owner", "/borrowers/team/operations", "borrower.not_found", 404},
		{"hidden operation from bob", "bob", "/operations/running", "operation.not_found", 404},
		{"same text id", "alice", "/operations/same-text", "operation.not_found", 404},
		{"missing operation", "owner", "/operations/missing", "operation.not_found", 404},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			requireProblem(
				t,
				api.as(testCase.user, http.MethodGet, testCase.path, nil),
				testCase.status,
				testCase.code,
			)
		})
	}

	expired := newOperationAPI(t, store, operationAccess{membershipUntil: now}, now)
	for _, testCase := range []struct {
		name, path, code string
	}{
		{"expired membership hides operation", "/operations/running", "operation.not_found"},
		{"expired membership hides borrower", "/borrowers/team/operations", "borrower.not_found"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			requireProblem(
				t,
				expired.as("alice", http.MethodGet, testCase.path, nil),
				404,
				testCase.code,
			)
		})
	}
}

func TestOperationHistoryStoreErrors(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	history := operationHistory(app.BorrowerData{Kind: appactor.BorrowerKindUser, ID: "alice"}, now)
	failedStore := operationInventory{err: errOperationRead}
	denied := apperror.New(apperror.KindForbidden, "request.denied", "identity lookup denied")

	for _, testCase := range []struct {
		name   string
		store  app.Store
		access operationAccess
		status int
		code   string
	}{
		{"unwired store", app.UnavailableOperations{}, operationAccess{}, 501, "api.not_implemented"},
		{"store failure", failedStore, operationAccess{}, 500, "internal"},
		{"access failure", operationInventory{records: history}, operationAccess{err: denied}, 403, "request.denied"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			api := newOperationAPI(t, testCase.store, testCase.access, now)
			for _, endpoint := range []struct{ name, path string }{
				{"running operation list", "/operations/running"},
				{"borrower operation list", "/borrowers/alice/operations"},
			} {
				t.Run(endpoint.name, func(t *testing.T) {
					t.Parallel()

					requireProblem(
						t,
						api.as("alice", http.MethodGet, endpoint.path, nil),
						testCase.status,
						testCase.code,
					)
				})
			}
		})
	}

	history[3].Failure.Code = "upstream returned private diagnostic text"
	api := newOperationAPI(t, operationInventory{records: history}, operationAccess{}, now)
	requireProblem(t, api.as("alice", http.MethodGet, "/operations/stopped", nil), 500, "internal")
}
