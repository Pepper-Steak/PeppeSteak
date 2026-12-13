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
			api.store.data.noKeys = true
			body := strings.TrimSuffix(createBody, "}") + `,"keyLookupEnabled":` + lookup + "}"
			expectVMStatus(
				t,
				api.call(t, "alice", http.MethodPost, createPath, "create-key", body),
				202,
			)

			if len(api.store.data.keys) != 0 ||
				api.store.data.vm.LookupEnabled != (lookup == "true") {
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
	if err != nil || operation.Target.Id != api.store.data.vm.ID || len(operation.Steps) != 5 ||
		operation.Status != "pending" {
		t.Fatalf("unexpected Operation %s", first.Body)
	}

	location := first.Header().Get("Location")
	expectVMStatus(t, api.call(t, "owner", http.MethodGet, location, "", ""), 200)
	expectVMStatus(t, api.call(t, "bob", http.MethodGet, location, "", ""), 200)
	expectVMStatus(t, api.call(t, "outsider", http.MethodGet, location, "", ""), 404)

	if !slices.Equal(api.store.data.keys, []string{"alice-key", "bob-key"}) ||
		!api.store.data.vm.LookupEnabled {
		t.Fatal("incorrect key snapshot or lookup default")
	}

	replay := create("alice", createBody)
	if replay.Body.String() != first.Body.String() || api.store.data.count != 1 {
		t.Fatal("non-idempotent replay")
	}

	members := api.store.data.scope.Members
	api.store.data.scope.Members = []string{"bob"}

	expectVMStatus(t, create("alice", createBody), 404)

	api.store.data.scope.Members = members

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

	if api.store.data.vm.LookupEnabled || api.store.data.vm.Lifecycle != domain.LifecycleCreating ||
		api.store.data.vm.ActiveOperationID != operation.Id || len(api.store.data.receipts) != 1 {
		t.Fatal("PATCH must only change lookup")
	}

	expectVMStatus(t, api.call(t, "bob", http.MethodPost, path+"/stop", "stop-001", ""), 409)
	api.store.data.vm.Lifecycle = "ready"
	api.store.data.vm.Observed = "running"
	api.store.data.vm.ActiveOperationID = ""

	for _, action := range []string{"stop", "start", "delete"} {
		method, url := http.MethodPost, path+"/"+action
		if action == "delete" {
			method, url = http.MethodDelete, path
		}

		expectVMStatus(t, api.call(t, "outsider", method, url, "foreign-key", ""), 404)
		expectVMStatus(t, api.call(t, "bob", method, url, action+"-request", ""), 202)
		api.store.data.vm.ActiveOperationID = ""
		api.store.data.vm.Observed = api.store.data.vm.Desired
	}

	if api.store.data.vm.Lifecycle != "deleting" || api.store.data.count != 1 {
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
	api.store.data.lease.Status = "paused"

	if submit("paused-001") != 409 {
		t.Fatal("paused loan accepted")
	}

	api.store.data.lease.Status = "active"
	api.store.data.offer.Hosts[0].Free.Cores = 0

	if submit("no-host-001") != 409 {
		t.Fatal("exceeded host capacity")
	}

	api.store.data.offer.Hosts[0].Free.Cores = 1

	api.store.data.fail = true
	if submit("retry-001") != 500 || api.store.data.count != 0 || api.store.data.vm.ID != "" {
		t.Fatal("partial transaction")
	}

	api.store.data.fail = false
	results := make(chan int, 2)

	for _, key := range []string{"retry-001", "other-001"} {
		go func() { results <- submit(key) }()
	}

	got := []int{<-results, <-results}
	slices.Sort(got)

	if !slices.Equal(got, []int{202, 409}) || api.store.data.count != 1 {
		t.Fatalf("concurrent reservations: %v", got)
	}
}

func TestInstanceConflictRetry(t *testing.T) {
	t.Parallel()

	api := newVMAPI(t)
	api.store.conflicts = 3
	submit := func() *httptest.ResponseRecorder {
		return api.call(t, "alice", http.MethodPost, createPath, "retry-key", createBody)
	}
	res := submit()
	expectVMStatus(t, res, 409)

	if !strings.Contains(res.Body.String(), "request.concurrent_update") {
		t.Fatalf("unexpected exhausted-retry response: %s", res.Body)
	}

	if api.store.data.count != 0 {
		t.Fatal("conflicted reservations committed")
	}

	api.store.conflicts = 1

	expectVMStatus(t, submit(), 202)

	if api.store.data.count != 1 {
		t.Fatal("retry must reserve exactly once")
	}
}
