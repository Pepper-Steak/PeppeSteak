package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

func TestInstanceCreationWithEmptyRegisteredKeys(t *testing.T) {
	t.Parallel()

	for _, lookup := range []string{"true", "false"} {
		t.Run(lookup, func(t *testing.T) {
			t.Parallel()

			api := newVMAPI(t)
			api.store.Data.NoKeys = true
			body := strings.TrimSuffix(createBody, "}") + `,"keyLookupEnabled":` + lookup + "}"
			expectVMStatus(
				t,
				api.call(t, "alice", http.MethodPost, createPath, "create-key", body),
				202,
			)

			if len(api.store.Data.Keys) != 0 ||
				api.store.Data.VM.LookupEnabled != (lookup == "true") {
				t.Fatal("an empty key snapshot must not change the requested lookup setting")
			}
		})
	}
}

func TestInstanceHTTPFlow(t *testing.T) {
	t.Parallel()

	api := newVMAPI(t)
	create := func(user, body string) *httptest.ResponseRecorder {
		return api.call(t, user, http.MethodPost, createPath, "create-001", body)
	}
	expectVMStatus(t, create("", createBody), 401)
	expectVMStatus(t, create("outsider", createBody), 404)
	expectVMStatus(t, create("alice", `{"name":"","templateId":"t","sizeId":"s"}`), 422)
	expectVMStatus(
		t,
		create("alice", `{"name":"vm","templateId":"t","sizeId":"s","keyLookupEnabled":null}`),
		422,
	)
	first := create("alice", createBody)
	expectVMStatus(t, first, 202)

	var operation openapi.Operation

	err := json.Unmarshal(first.Body.Bytes(), &operation)
	if err != nil || operation.Target.Id != api.store.Data.VM.ID || len(operation.Steps) != 5 ||
		operation.Status != "pending" {
		t.Fatalf("unexpected Operation %s", first.Body)
	}

	location := first.Header().Get("Location")
	expectVMStatus(t, api.call(t, "owner", http.MethodGet, location, "", ""), 200)
	expectVMStatus(t, api.call(t, "bob", http.MethodGet, location, "", ""), 200)
	expectVMStatus(t, api.call(t, "outsider", http.MethodGet, location, "", ""), 404)

	if !slices.Equal(api.store.Data.Keys, []string{"alice-key", "bob-key"}) ||
		!api.store.Data.VM.LookupEnabled {
		t.Fatal("incorrect key snapshot or lookup default")
	}

	replay := create("alice", createBody)
	if replay.Body.String() != first.Body.String() || api.store.Data.Reserved != 1 {
		t.Fatal("non-idempotent replay")
	}

	members := api.store.Data.CallerScope.Members
	api.store.Data.CallerScope.Members = []string{"bob"}

	expectVMStatus(t, create("alice", createBody), 404)

	api.store.Data.CallerScope.Members = members

	expectVMStatus(t, create("alice", strings.Replace(createBody, "demo", "other", 1)), 422)

	path := "/api/v1/instances/" + operation.Target.Id
	expectVMStatus(t, api.call(t, "bob", http.MethodPatch, path, "", "{}"), 422)
	patched := api.call(t, "bob", http.MethodPatch, path, "", `{"keyLookupEnabled":false}`)
	expectVMStatus(t, patched, 200)

	var instance openapi.Instance

	err = json.Unmarshal(patched.Body.Bytes(), &instance)
	if err != nil {
		t.Fatal(err)
	}

	if instance.Id != operation.Target.Id || instance.KeyLookupEnabled ||
		instance.Borrower != (openapi.BorrowerRef{Kind: openapi.BorrowerKindOrganization, Id: "team"}) ||
		instance.ActiveOperationId == nil || *instance.ActiveOperationId != operation.Id ||
		instance.ObservedAt != nil {
		t.Fatalf("PATCH response: %+v", instance)
	}

	if api.store.Data.VM.LookupEnabled || api.store.Data.VM.Lifecycle != domain.LifecycleCreating ||
		api.store.Data.VM.ActiveOperationID != operation.Id || len(api.store.Data.Receipts) != 1 {
		t.Fatal("PATCH must only change lookup")
	}

	expectVMStatus(t, api.call(t, "bob", http.MethodPost, path+"/stop", "stop-001", ""), 409)
	api.store.Data.VM.Lifecycle = "ready"
	api.store.Data.VM.Observed = "running"
	api.store.Data.VM.ActiveOperationID = ""

	for _, action := range []string{"stop", "start", "delete"} {
		method, url := http.MethodPost, path+"/"+action
		if action == "delete" {
			method, url = http.MethodDelete, path
		}

		expectVMStatus(t, api.call(t, "outsider", method, url, "foreign-key", ""), 404)
		expectVMStatus(t, api.call(t, "bob", method, url, action+"-request", ""), 202)
		api.store.Data.VM.ActiveOperationID = ""
		api.store.Data.VM.Observed = api.store.Data.VM.Desired
	}

	if api.store.Data.VM.Lifecycle != "deleting" || api.store.Data.Reserved != 1 {
		t.Fatal("delete must retain reservation")
	}

	expectVMStatus(
		t,
		api.call(t, "alice", http.MethodPatch, path, "", `{"keyLookupEnabled":true}`),
		409,
	)
}

func TestInstanceReservation(t *testing.T) {
	t.Parallel()

	api := newVMAPI(t)
	submit := func(key string) int { return api.call(t, "alice", http.MethodPost, createPath, key, createBody).Code }
	api.store.Data.ActiveLease.Status = "paused"

	if submit("paused-001") != 409 {
		t.Fatal("paused loan accepted")
	}

	api.store.Data.ActiveLease.Status = "active"
	api.store.Data.SizeOffer.Hosts[0].Free.Cores = 0

	if submit("no-host-001") != 409 {
		t.Fatal("exceeded host capacity")
	}

	api.store.Data.SizeOffer.Hosts[0].Free.Cores = 1

	api.store.Data.FailReceipt = true
	if submit("retry-001") != 500 || api.store.Data.Reserved != 0 || api.store.Data.VM.ID != "" {
		t.Fatal("partial transaction")
	}

	api.store.Data.FailReceipt = false
	results := make(chan int, 2)

	for _, key := range []string{"retry-001", "other-001"} {
		go func() { results <- submit(key) }()
	}

	got := []int{<-results, <-results}
	slices.Sort(got)

	if !slices.Equal(got, []int{202, 409}) || api.store.Data.Reserved != 1 {
		t.Fatalf("concurrent reservations: %v", got)
	}
}

func TestInstanceConflictRetry(t *testing.T) {
	t.Parallel()

	api := newVMAPI(t)
	api.store.Conflicts = 3
	submit := func() *httptest.ResponseRecorder {
		return api.call(t, "alice", http.MethodPost, createPath, "retry-key", createBody)
	}
	res := submit()
	expectVMStatus(t, res, 409)

	if !strings.Contains(res.Body.String(), "request.concurrent_update") {
		t.Fatalf("unexpected exhausted-retry response: %s", res.Body)
	}

	if api.store.Data.Reserved != 0 {
		t.Fatal("conflicted reservations committed")
	}

	api.store.Conflicts = 1

	expectVMStatus(t, submit(), 202)

	if api.store.Data.Reserved != 1 {
		t.Fatal("retry must reserve exactly once")
	}
}
