package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	appoperations "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	presoperations "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
)

type vmStore struct {
	mu        sync.Mutex
	data      vmTx
	conflicts int
}

type vmTx struct {
	scope      app.Scope
	lease      app.Lease
	offer      app.Offer
	vm         domain.Snapshot
	receipts   map[[2]string]appoperations.Receipt
	operations map[string]appoperations.OperationView
	keys       []string
	count, seq int
	fail       bool
	noKeys     bool
	readError  error
}

func (s *vmStore) Transact(_ context.Context, fn func(app.Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx := s.data
	tx.receipts = maps.Clone(tx.receipts)
	tx.operations = maps.Clone(tx.operations)

	err := fn(&tx)
	if err == nil && s.conflicts > 0 {
		s.conflicts--

		return app.ErrConcurrentUpdate
	}

	if err == nil {
		s.data = tx
	}

	return err
}

func (s *vmTx) Scope(string, time.Time) (app.Scope, error) { return s.scope, nil }

func (s *vmTx) Lease(string, string) (app.Lease, error) { return s.lease, nil }

func (s *vmTx) Instance(id string) (domain.Snapshot, error) {
	if id != s.vm.ID {
		return domain.Snapshot{}, apperror.NotFound("instance.not_found")
	}

	return s.vm, nil
}

func (s *vmTx) Offer(string, string) (app.Offer, error) { return s.offer, nil }

func (s *vmTx) PublicKeys(id string) ([]string, error) {
	if s.noKeys {
		return nil, nil
	}

	return []string{id + "-key"}, nil
}

func (s *vmTx) Reserve(_, _ string, _ lending.Reservation) error {
	s.count++
	s.lease.Free.Instances--

	return nil
}

func (s *vmTx) Save(state *domain.Snapshot) error {
	s.vm = *state

	return nil
}

func (s *vmTx) FindReceipt(
	_ context.Context,
	actor, key string,
) (appoperations.Receipt, bool, error) {
	r, ok := s.receipts[[2]string{actor, key}]

	return r, ok, nil
}

func (s *vmTx) Operation(id string) (appoperations.OperationView, bool, error) {
	op, ok := s.operations[id]

	return op, ok, s.readError
}

func (s *vmTx) CancelCreation(id string, now time.Time) error {
	op := s.operations[id]
	op.Status = "canceled"
	op.UpdatedAt = now
	s.operations[id] = op

	return nil
}

func (*vmTx) IsOwner(id string) (bool, error) { return id == "owner", nil }

var errVMWrite = errors.New("test write failure")

func (s *vmTx) AddReceipt(_ context.Context, receipt *appoperations.Receipt) error {
	if s.fail {
		return errVMWrite
	}

	s.receipts[[2]string{receipt.ActorID, receipt.Key}] = *receipt
	s.operations[receipt.Operation.ID] = receipt.Operation

	return nil
}

func (s *vmTx) SaveOperationKeys(operationID string, keys []string) error {
	if s.operations[operationID].Kind == app.Create {
		s.keys = keys
	}

	return nil
}

func (s *vmTx) NewID(kind string) string {
	s.seq++

	return fmt.Sprintf("%s-%d", kind, s.seq)
}

type vmSessions struct{}

func (vmSessions) Authenticate(_ context.Context, token string) (appactor.Principal, error) {
	return appactor.Principal{UserID: token, Role: "borrower"}, nil
}

const (
	createPath = "/api/v1/borrowers/team/instances"
	createBody = `{"name":"demo","sizeId":"size","templateId":"linux"}`
)

type vmAPI struct {
	store  *vmStore
	client *apiClient
}

func newVMStore() *vmStore {
	resources := app.Resources{Cores: 1, MemoryMiB: 512, StorageGiB: 4, Instances: 1}

	return &vmStore{
		data: vmTx{
			scope: app.Scope{
				Borrower: appoperations.BorrowerData{Kind: "organization", ID: "team"},
				Members:  []string{"alice", "bob"},
			},
			lease: app.Lease{
				ID:        "lease",
				Status:    "active",
				ExpiresAt: time.Now().Add(time.Hour),
				Free:      resources,
				FreeIPs:   []string{"192.0.2.10"},
			},
			offer: app.Offer{
				Enabled: true,
				Size:    resources,
				Hosts:   []app.Host{{ID: "host", Free: resources}},
			},
			receipts:   make(map[[2]string]appoperations.Receipt),
			operations: make(map[string]appoperations.OperationView),
		},
	}
}

func newVMAPI(t *testing.T) *vmAPI {
	t.Helper()

	store := newVMStore()
	instances := app.NewService(store, appclock.Func(time.Now))
	operations := appoperations.NewLegacyQueries(
		operationAccess{},
		appclock.Func(time.Now),
		appoperations.UnavailableDetails{},
		instances,
	)
	server := httpapi.NewServer(httpapi.Handlers{
		Instances:        pres.Handler{Service: instances},
		OperationQueries: presoperations.NewHandler(operations, nil),
	})

	return newVMAPIWithServer(t, store, server)
}

func newVMAPIWithServer(
	t *testing.T,
	store *vmStore,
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

	api.store.data.vm.Lifecycle = lifecycle
	instance := api.store.data.vm
	creation := api.store.data.operations[instance.ActiveOperationID]
	creation.Status = status

	creation.Failure = &appoperations.OperationFailureView{
		Step: "configure_cloud_init",
		Code: "instance.test_failure",
	}
	if lifecycle == domain.LifecycleAwaitingFirstBoot {
		creation.Failure.Step = "await_host_key"
	}

	api.store.data.operations[creation.ID] = creation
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

		reservationCount, remaining := api.store.data.count, api.store.data.lease.Free
		rejected := deleteVM()
		requireProblem(t, response{
			status: rejected.Code, header: rejected.Header(), body: rejected.Body.Bytes(),
		}, http.StatusConflict, "instance.state_conflict")

		after := api.call(t, "alice", http.MethodGet, location, "", "")
		expectVMStatus(t, after, http.StatusOK)

		if api.store.data.vm != instance || before.Body.String() != after.Body.String() ||
			api.store.data.count != reservationCount || api.store.data.lease.Free != remaining ||
			len(api.store.data.operations) != 1 || len(api.store.data.receipts) != 1 {
			t.Fatal("rejected deletion changed the VM, operation, reservation, or receipt")
		}

		return
	}

	api.store.data.fail = true

	expectVMStatus(t, deleteVM(), 500)

	if api.store.data.vm != instance || api.store.data.operations[creation.ID].Status != status {
		t.Fatal("failed deletion did not roll back")
	}

	api.store.data.fail = false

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
		len(api.store.data.receipts) != 2 {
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

	saved := api.store.data.vm
	if saved.ActiveOperationID != deletion.Id || saved.Lifecycle != domain.LifecycleDeleting ||
		saved.IPAddress != address || api.store.data.count != 1 || api.store.data.lease.Free.Instances != 0 {
		t.Fatal("deletion must leave the reservation in place")
	}
}
