package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute/computetest"
	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	appoperations "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	presoperations "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
)

type vmSessions struct{}

func (vmSessions) Authenticate(
	_ context.Context,
	token string,
) (appidentity.AuthenticatedSession, error) {
	return tokenSession(token), nil
}

const (
	createPath = "/api/v1/borrowers/team/instances"
	createBody = `{"name":"demo","sizeId":"size","templateId":"linux"}`
)

type vmAPI struct {
	store  *computetest.Store
	client *apiClient
}

func newVMAPI(t *testing.T) *vmAPI {
	t.Helper()

	store := computetest.NewStore(time.Now())
	instances := app.NewService(store, appclock.Func(time.Now))
	operations := appoperations.NewLegacyQueries(
		operationAccess{},
		appclock.Func(time.Now),
		appoperations.UnavailableDetails{},
		app.NewOperations(
			store,
			&computetest.Access{MemberUntil: time.Now().Add(time.Hour)},
			appclock.Func(time.Now),
		),
	)
	server := httpapi.NewServer(httpapi.Handlers{
		Instances:        pres.Handler{Service: instances},
		OperationQueries: presoperations.NewHandler(operations, nil),
	})

	return newVMAPIWithServer(t, store, server)
}

func newVMAPIWithServer(
	t *testing.T,
	store *computetest.Store,
	server openapi.StrictServerInterface,
) *vmAPI {
	t.Helper()

	return &vmAPI{
		store:  store,
		client: newTestAPI(t, withAPI(server, vmSessions{})),
	}
}

func (api *vmAPI) call(
	t *testing.T,
	user, method, path, key, body string,
) *httptest.ResponseRecorder {
	t.Helper()

	headers := map[string]string{"Origin": testOrigin, "Sec-Fetch-Site": "same-origin"}

	if body != "" {
		headers["Content-Type"] = "application/json"
	}

	if key != "" {
		headers["Idempotency-Key"] = key
	}

	if user != "" {
		headers["Cookie"] = httpapi.SessionCookieName + "=" + user
	}

	return api.client.rawRecorder(method, path, []byte(body), headers)
}

func expectVMStatus(t *testing.T, r *httptest.ResponseRecorder, want int) {
	t.Helper()

	if r.Code != want {
		t.Fatalf("status %d, want %d: %s", r.Code, want, r.Body)
	}
}

func testDeleteAfterCreation(t *testing.T, lifecycle domain.Lifecycle, status string) {
	t.Helper()

	api := newVMAPI(t)
	create := func() *httptest.ResponseRecorder {
		return api.call(t, "alice", http.MethodPost, createPath, "create-key", createBody)
	}
	first := create()
	expectVMStatus(t, first, 202)

	api.store.Data.VM.Lifecycle = lifecycle
	instance := api.store.Data.VM
	creation := api.store.Data.Operations[instance.ActiveOperationID]
	creation.Status = status

	creation.Failure = &appoperations.OperationFailureView{
		Step: "configure_cloud_init",
		Code: "instance.test_failure",
	}
	if lifecycle == domain.LifecycleAwaitingFirstBoot {
		creation.Failure.Step = "await_host_key"
	}

	api.store.Data.Operations[creation.ID] = creation
	deleteVM := func() *httptest.ResponseRecorder {
		return api.call(
			t,
			"alice",
			http.MethodDelete,
			"/api/v1/instances/"+instance.ID,
			"delete-key",
			"",
		)
	}

	if status == "pending" || status == "running" {
		location := first.Header().Get("Location")
		before := api.call(t, "alice", http.MethodGet, location, "", "")
		expectVMStatus(t, before, http.StatusOK)

		reservationCount, remaining := api.store.Data.Reserved, api.store.Data.ActiveLease.Free
		rejected := deleteVM()
		requireProblem(t, response{
			status: rejected.Code, header: rejected.Header(), body: rejected.Body.Bytes(),
		}, http.StatusConflict, "instance.state_conflict")

		after := api.call(t, "alice", http.MethodGet, location, "", "")
		expectVMStatus(t, after, http.StatusOK)

		if api.store.Data.VM != instance || before.Body.String() != after.Body.String() ||
			api.store.Data.Reserved != reservationCount || api.store.Data.ActiveLease.Free != remaining ||
			len(api.store.Data.Operations) != 1 || len(api.store.Data.Receipts) != 1 {
			t.Fatal("rejected deletion changed the VM, operation, reservation, or receipt")
		}

		return
	}

	api.store.Data.FailReceipt = true

	expectVMStatus(t, deleteVM(), 500)

	if api.store.Data.VM != instance || api.store.Data.Operations[creation.ID].Status != status {
		t.Fatal("failed deletion did not roll back")
	}

	api.store.Data.FailReceipt = false

	accepted := deleteVM()
	expectVMStatus(t, accepted, 202)
	checkAcceptedDeletion(t, api, accepted, instance.IPAddress)
	poll := api.call(t, "alice", http.MethodGet, first.Header().Get("Location"), "", "")
	expectVMStatus(t, poll, 200)

	if !strings.Contains(poll.Body.String(), `"status":"canceled"`) ||
		!strings.Contains(poll.Body.String(), `"code":"instance.test_failure"`) {
		t.Fatalf("creation cancellation is not visible: %s", poll.Body)
	}

	if create().Body.String() != first.Body.String() ||
		deleteVM().Body.String() != accepted.Body.String() ||
		len(api.store.Data.Receipts) != 2 {
		t.Fatal("replays must retain the two original receipts")
	}
}

func checkAcceptedDeletion(
	t *testing.T,
	api *vmAPI,
	res *httptest.ResponseRecorder,
	address string,
) {
	t.Helper()

	var deletion openapi.Operation

	err := json.Unmarshal(res.Body.Bytes(), &deletion)
	if err != nil || deletion.Kind != app.Delete || deletion.Status != "pending" ||
		deletion.Steps == nil || len(deletion.Steps) != 0 ||
		res.Header().Get("Location") != "/api/v1/operations/"+deletion.Id {
		t.Fatalf("unexpected deletion acceptance: %s", res.Body)
	}

	saved := api.store.Data.VM
	if saved.ActiveOperationID != deletion.Id || saved.Lifecycle != domain.LifecycleDeleting ||
		saved.IPAddress != address || api.store.Data.Reserved != 1 || api.store.Data.ActiveLease.Free.Instances != 0 {
		t.Fatal("deletion must leave the reservation in place")
	}
}
