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

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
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
	receipts   map[[2]string]app.Receipt
	keys       []string
	count, seq int
	fail       bool
}

func (s *vmStore) Transact(_ context.Context, fn func(app.Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx := s.data
	tx.receipts = maps.Clone(tx.receipts)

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
func (*vmTx) PublicKeys(id string) ([]string, error)    { return []string{id + "-key"}, nil }
func (s *vmTx) Reserve(_, _ string, _ lending.Reservation) error {
	s.count++
	s.lease.Free.Instances--

	return nil
}

func (s *vmTx) Save(state *domain.Snapshot) error {
	s.vm = *state

	return nil
}

func (s *vmTx) Receipt(actor, key string) (app.Receipt, bool, error) {
	r, ok := s.receipts[[2]string{actor, key}]

	return r, ok, nil
}

func (s *vmTx) Operation(id string) (lending.OperationView, bool, error) {
	for key := range s.receipts {
		r := s.receipts[key]
		if r.Operation.ID == id {
			return r.Operation, true, nil
		}
	}

	return lending.OperationView{}, false, nil
}

func (*vmTx) IsOwner(id string) (bool, error) { return id == "owner", nil }

var errVMWrite = errors.New("test write failure")

func (s *vmTx) Accept(r *app.Receipt, keys []string) error {
	if s.fail {
		return errVMWrite
	}

	s.receipts[[2]string{r.Operation.RequestedBy, r.Request.Key}] = *r
	s.keys = keys

	return nil
}

func (s *vmTx) NewID(kind string) string {
	s.seq++

	return fmt.Sprintf("%s-%d", kind, s.seq)
}

type vmSessions struct{}

func (vmSessions) Authenticate(_ context.Context, token string) (identity.Principal, error) {
	return identity.Principal{UserID: token, Role: "borrower"}, nil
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
				Borrower: lending.BorrowerData{Kind: "organization", ID: "team"},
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
			receipts: make(map[[2]string]app.Receipt),
		},
	}
	server := httpapi.NewServer(
		nil,
		nil,
		nil,
		pres.Handler{Service: app.NewService(store, time.Now)},
	)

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

	expectVMStatus(t, create("alice", strings.Replace(createBody, "demo", "other", 1)), 422)

	path := "/api/v1/instances/" + operation.Target.Id
	expectVMStatus(t, api.call(t, "bob", http.MethodPatch, path, "", "{}"), 422)
	expectVMStatus(
		t,
		api.call(t, "bob", http.MethodPatch, path, "", `{"keyLookupEnabled":false}`),
		200,
	)

	if api.store.data.vm.LookupEnabled || len(api.store.data.receipts) != 1 {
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
	expectVMStatus(t, submit(), 409)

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
	api.store.data.scope = app.Scope{Borrower: lending.BorrowerData{ID: "alice", Kind: "user"}}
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
