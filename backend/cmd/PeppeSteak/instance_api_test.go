package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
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
	lendinghandler "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/lending"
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
func (s *vmTx) Lease(string, string) (app.Lease, error)    { return s.lease, nil }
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
	store *vmStore
	http  http.Handler
}

func newVMAPI() *vmAPI {
	resources := app.Resources{Cores: 1, MemoryMiB: 512, StorageGiB: 4, Instances: 1}
	store := &vmStore{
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
	instances := app.NewService(store, appclock.Func(time.Now))
	operations := appoperations.NewLegacyQueries(nil, appclock.Func(time.Now), nil, instances)
	server := httpapi.NewServer(httpapi.Handlers{
		Instances:        pres.Handler{Service: instances},
		OperationQueries: presoperations.NewHandler(operations),
	})

	return &vmAPI{
		store: store,
		http: httpapi.NewHandler(
			httpapi.Config{
				Server:        server,
				Authenticator: vmSessions{},
				Logger:        slog.New(slog.DiscardHandler),
				AllowedOrigin: testOrigin,
			},
		),
	}
}

func TestOperationPollingWithoutLending(t *testing.T) {
	t.Parallel()

	api := newVMAPI()
	path := "/api/v1/operations/missing"
	expectVMStatus(t, api.call(t, "alice", http.MethodGet, path, "", ""), http.StatusNotImplemented)
	api.store.data.readError = errVMWrite
	expectVMStatus(
		t,
		api.call(t, "alice", http.MethodGet, path, "", ""),
		http.StatusInternalServerError,
	)
	api.store.data.readError = apperror.New(
		apperror.KindForbidden,
		"auth.owner_required",
		"forbidden",
	)
	expectVMStatus(t, api.call(t, "alice", http.MethodGet, path, "", ""), http.StatusForbidden)
}

func TestOperationPollingWithoutStore(t *testing.T) {
	t.Parallel()

	for _, handler := range []*lendinghandler.Handler{nil, lendinghandler.NewHandler(nil)} {
		server := httpapi.NewServer(httpapi.Handlers{Lending: handler, Instances: pres.Handler{}})
		api := vmAPI{http: httpapi.NewHandler(httpapi.Config{
			Server: server, Authenticator: vmSessions{}, Logger: slog.New(slog.DiscardHandler),
			AllowedOrigin: testOrigin,
		})}
		path := "/api/v1/operations/missing"
		expectVMStatus(t, api.call(t, "", http.MethodGet, path, "", ""), http.StatusUnauthorized)
		expectVMStatus(
			t,
			api.call(t, "alice", http.MethodGet, path, "", ""),
			http.StatusNotImplemented,
		)
	}
}

func (api *vmAPI) call(
	t *testing.T,
	user, method, path, key, body string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("Sec-Fetch-Site", "same-origin")

	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}

	if user != "" {
		req.Header.Set("Cookie", httpapi.SessionCookieName+"="+user)
	}

	rec := httptest.NewRecorder()
	api.http.ServeHTTP(rec, req)

	return rec
}

func expectVMStatus(t *testing.T, r *httptest.ResponseRecorder, want int) {
	t.Helper()

	if r.Code != want {
		t.Fatalf("status %d, want %d: %s", r.Code, want, r.Body)
	}
}

func TestDeleteRejectedForUnavailableLending(t *testing.T) {
	t.Parallel()

	for _, leaseStatus := range []string{"paused", "terminating", "terminated", "expired"} {
		t.Run(leaseStatus, func(t *testing.T) {
			t.Parallel()

			api := newVMAPI()
			expectVMStatus(
				t,
				api.call(t, "alice", http.MethodPost, createPath, "create-key", createBody),
				202,
			)
			instance := &api.store.data.vm
			instance.Lifecycle = domain.LifecycleReady
			instance.ActiveOperationID = ""

			if leaseStatus == "expired" {
				api.store.data.lease.ExpiresAt = time.Now()
			} else {
				api.store.data.lease.Status = leaseStatus
			}

			res := api.call(
				t,
				"alice",
				http.MethodDelete,
				"/api/v1/instances/"+instance.ID,
				"delete-key",
				"",
			)
			expectVMStatus(t, res, 409)

			if !strings.Contains(res.Body.String(), "lending.inactive") ||
				instance.Lifecycle != domain.LifecycleReady || api.store.data.count != 1 ||
				len(api.store.data.receipts) != 1 {
				t.Fatalf("unexpected rejection: %s", res.Body)
			}
		})
	}
}

func TestDeleteAfterInterruptedCreation(t *testing.T) {
	t.Parallel()

	for _, lifecycle := range []string{domain.LifecycleCreating, domain.LifecycleAwaitingFirstBoot} {
		for _, status := range []string{"failed", "waiting_for_input", "pending", "running"} {
			t.Run(lifecycle+"/"+status, func(t *testing.T) {
				t.Parallel()
				testDeleteAfterCreation(t, lifecycle, status)
			})
		}
	}
}

func testDeleteAfterCreation(t *testing.T, lifecycle, status string) {
	t.Helper()

	api := newVMAPI()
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

func TestInstanceCreationWithEmptyRegisteredKeys(t *testing.T) {
	t.Parallel()

	for _, lookup := range []string{"true", "false"} {
		t.Run(lookup, func(t *testing.T) {
			t.Parallel()

			api := newVMAPI()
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

	api := newVMAPI()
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

func TestInstancePowerAlreadyAtTarget(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		action, power, kind, step string
	}{
		{"start", domain.PowerRunning, app.Start, "power_on"},
		{"stop", domain.PowerStopped, app.Stop, "power_off"},
	} {
		t.Run(testCase.action, func(t *testing.T) {
			t.Parallel()

			api := newVMAPI()
			created := api.call(t, "alice", http.MethodPost, createPath, "create-key", createBody)
			expectVMStatus(t, created, http.StatusAccepted)

			instance := api.store.data.vm
			instance.Lifecycle = domain.LifecycleReady
			instance.Desired = testCase.power
			instance.Observed = testCase.power
			instance.ObservedAt = time.Unix(100, 0).UTC()
			instance.ActiveOperationID = ""
			api.store.data.vm = instance
			path := "/api/v1/instances/" + instance.ID + "/" + testCase.action

			first := api.call(t, "alice", http.MethodPost, path, "power-key", "")
			expectVMStatus(t, first, http.StatusAccepted)

			var operation openapi.Operation

			err := json.Unmarshal(first.Body.Bytes(), &operation)
			if err != nil || operation.Id == "" || string(operation.Kind) != testCase.kind ||
				operation.Target.Id != instance.ID || operation.Status != "pending" ||
				len(operation.Steps) != 1 || string(operation.Steps[0].Name) != testCase.step ||
				operation.Steps[0].Status != "pending" {
				t.Fatalf("unexpected power Operation: %s", first.Body)
			}

			location := first.Header().Get("Location")
			if location != "/api/v1/operations/"+operation.Id {
				t.Fatalf("unexpected Operation Location: %q", location)
			}

			poll := api.call(t, "alice", http.MethodGet, location, "", "")
			expectVMStatus(t, poll, http.StatusOK)

			if poll.Body.String() != first.Body.String() {
				t.Fatalf("stored Operation differs from acceptance: %s", poll.Body)
			}

			replay := api.call(t, "alice", http.MethodPost, path, "power-key", "")
			expectVMStatus(t, replay, http.StatusAccepted)

			if replay.Body.String() != first.Body.String() ||
				replay.Header().Get("Location") != location {
				t.Fatal("replay must return the original acceptance")
			}

			expectVMStatus(
				t,
				api.call(t, "alice", http.MethodPost, path, "another-key", ""),
				http.StatusConflict,
			)

			instance.ActiveOperationID = operation.Id
			if api.store.data.vm != instance || len(api.store.data.operations) != 2 ||
				len(api.store.data.receipts) != 2 || api.store.data.count != 1 {
				t.Fatal(
					"power requests changed observations or duplicated the operation or reservation",
				)
			}
		})
	}
}

func TestInstanceReservation(t *testing.T) {
	t.Parallel()

	api := newVMAPI()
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

	api := newVMAPI()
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

func TestPersonalInstanceKeys(t *testing.T) {
	t.Parallel()

	api := newVMAPI()
	api.store.data.scope = app.Scope{
		Borrower: appoperations.BorrowerData{ID: "alice", Kind: "user"},
	}
	path := "/api/v1/borrowers/alice/instances"
	body := `{"name":"vm","sizeId":"size","templateId":"linux","keyLookupEnabled":false,"sshKeyIds":["not-my-key"]}`
	create := func() *httptest.ResponseRecorder {
		return api.call(t, "alice", http.MethodPost, path, "personal-vm", body)
	}
	api.store.data.offer.Enabled = false

	expectVMStatus(t, create(), 422)

	api.store.data.offer.Enabled = true
	expiry := api.store.data.lease.ExpiresAt
	api.store.data.lease.ExpiresAt = time.Now().Add(-time.Minute)

	expectVMStatus(t, create(), 409)

	api.store.data.lease.ExpiresAt = expiry

	expectVMStatus(t, create(), 202)

	if api.store.data.vm.LookupEnabled ||
		!slices.Equal(api.store.data.keys, []string{"alice-key"}) {
		t.Fatal("keys must come from the borrower even with lookup disabled")
	}
}
