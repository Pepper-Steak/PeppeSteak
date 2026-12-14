package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute/computetest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/unavailable"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const (
	adminLendingPath = "/api/v1/admin/lendings/lease/instances"
	adminDeletePath  = "/api/v1/admin/instances/vm-1"
	adminKey         = "admin-delete-key"
)

type adminAudit struct {
	mu     sync.Mutex
	events []appaudit.Event
}

func (a *adminAudit) Record(_ context.Context, event *appaudit.Event) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.events = append(a.events, *event)
}

func (a *adminAudit) actions() []string {
	a.mu.Lock()
	defer a.mu.Unlock()

	actions := make([]string, 0, len(a.events))
	for index := range a.events {
		actions = append(actions, a.events[index].Action+"/"+a.events[index].Reason)
	}

	return actions
}

type adminReader struct{ views []app.InstanceView }

func (r adminReader) ListLendingInstances(
	_ context.Context,
	lendingID string,
) ([]app.InstanceView, error) {
	if lendingID != "lease" {
		return nil, apperror.NotFound("inventory.missing")
	}

	return r.views, nil
}

type adminAccess struct{}

func (adminAccess) IsLender(_ context.Context, caller appactor.Principal) (bool, error) {
	return caller.UserID == "owner", nil
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Unix(1_800_000_000, 0).UTC() }

func operationView(id, status string) processmanager.OperationView {
	return processmanager.OperationView{
		ID: id, Kind: app.Create, TargetType: "instance", TargetID: "vm-1",
		Borrower:  processmanager.BorrowerData{ID: "team", Kind: "organization"},
		LendingID: "lease", RequestedBy: "alice", Status: status,
	}
}

type adminFixture struct {
	*vmAPI

	audit *adminAudit
}

func newAdminFixture(t *testing.T, lendingStatus string) *adminFixture {
	t.Helper()

	store := computetest.NewStore(time.Now())
	audit := &adminAudit{}

	store.Data.ActiveLease.Status = lendingStatus
	store.Data.ActiveLease.Free.Instances = 0
	store.Data.Reserved = 1
	store.Data.VM = domain.Snapshot{
		ID: "vm-1", Name: "demo", BorrowerID: "team", BorrowerKind: "organization",
		LendingID: "lease", TemplateID: "linux", SizeID: "size", HostID: "host",
		IPAddress: "192.0.2.10", Lifecycle: domain.LifecycleReady,
		Desired: domain.PowerRunning, Observed: domain.PowerRunning,
		LookupEnabled: true, CreatedAt: time.Unix(1_700_000_000, 0).UTC(),
	}

	views := []app.InstanceView{{
		ID: "vm-1", Name: "demo", LendingID: "lease", TemplateID: "linux", SizeID: "size",
		Borrower:  appactor.BorrowerReference{OrganizationID: "team"},
		Lifecycle: string(domain.LifecycleReady), DesiredState: string(domain.PowerRunning),
		ObservedState: string(domain.PowerRunning), IPAddress: "192.0.2.10", KeyLookupEnabled: true,
		CreatedAt: time.Unix(1_700_000_000, 0).UTC(),
	}}
	clock := fixedClock{}
	admin := pres.NewAdminHandler(
		app.NewAdminInstanceQueries(adminReader{views: views}, adminAccess{}, clock, audit),
		app.NewAdminDeletion(store, adminAccess{}, clock, audit),
	)
	api := newVMAPIWithServer(t, store, httpapi.NewServer(
		httpapi.Handlers{Instances: pres.Handler{}, AdminInstances: admin},
	))

	return &adminFixture{vmAPI: api, audit: audit}
}

func (*adminFixture) problem(
	t *testing.T,
	res *httptest.ResponseRecorder,
	status int,
	code string,
) {
	t.Helper()
	requireProblem(t, response{
		status: res.Code, header: res.Header(), body: res.Body.Bytes(),
	}, status, code)
}

func (f *adminFixture) unchanged(t *testing.T) {
	t.Helper()

	vm := f.store.Data.VM
	if vm.Lifecycle != domain.LifecycleReady || vm.ActiveOperationID != "" ||
		len(f.store.Data.Operations) != 0 || len(f.store.Data.Receipts) != 0 {
		t.Fatalf("rejected deletion changed state: %+v", vm)
	}
}

func TestAdminDeleteInstanceAcceptsTerminatedLending(t *testing.T) {
	t.Parallel()

	api := newAdminFixture(t, "terminated")
	res := api.call(t, "owner", http.MethodDelete, adminDeletePath, adminKey, "")
	expectVMStatus(t, res, http.StatusAccepted)

	var operation openapi.Operation

	err := json.Unmarshal(res.Body.Bytes(), &operation)
	if err != nil || operation.Kind != app.Delete || operation.Status != "pending" ||
		operation.Target.Id != "vm-1" || operation.RequestedBy == nil ||
		*operation.RequestedBy != "owner" || operation.Borrower.Id != "team" ||
		res.Header().Get("Location") != "/api/v1/operations/"+operation.Id {
		t.Fatalf("unexpected acceptance: %s", res.Body)
	}

	saved := api.store.Data.VM
	if saved.Lifecycle != domain.LifecycleDeleting || saved.ActiveOperationID != operation.Id {
		t.Fatalf("instance was not marked deleting: %+v", saved)
	}

	// 容量と IP は Worker が削除を確認するまで戻さない（D-46）。
	if saved.IPAddress != "192.0.2.10" || api.store.Data.Reserved != 1 ||
		api.store.Data.ActiveLease.Free.Instances != 0 {
		t.Fatal("acceptance must not release capacity or the IP")
	}

	if got := api.audit.actions(); len(got) != 1 || got[0] != "admin_delete_instance/normal" {
		t.Fatalf("audit = %v", got)
	}

	view, found, err := app.NewOperations(api.store, &computetest.Access{}, appclock.Func(time.Now)).
		FindOperation(
			appactor.WithPrincipal(t.Context(), appactor.Principal{UserID: "owner", Role: "owner"}),
			appactor.Principal{UserID: "owner", Role: "owner"},
			operation.Id,
		)
	if err != nil || !found || view.RequestedBy != "owner" {
		t.Fatalf("lender cannot poll the operation: %v %v", found, err)
	}
}

func TestAdminDeleteInstanceReplay(t *testing.T) {
	t.Parallel()

	api := newAdminFixture(t, "terminated")
	first := api.call(t, "owner", http.MethodDelete, adminDeletePath, adminKey, "")
	second := api.call(t, "owner", http.MethodDelete, adminDeletePath, adminKey, "")
	expectVMStatus(t, first, http.StatusAccepted)
	expectVMStatus(t, second, http.StatusAccepted)

	if first.Body.String() != second.Body.String() || len(api.store.Data.Operations) != 1 ||
		len(api.store.Data.Receipts) != 1 || len(api.audit.actions()) != 1 {
		t.Fatalf("replay created another operation: %s / %s", first.Body, second.Body)
	}

	other := api.call(t, "owner", http.MethodDelete, adminDeletePath, "another-key-1", "")
	api.problem(t, other, http.StatusConflict, "instance.state_conflict")

	mismatch := api.call(
		t,
		"owner",
		http.MethodDelete,
		"/api/v1/admin/instances/vm-2",
		adminKey,
		"",
	)
	api.problem(t, mismatch, http.StatusUnprocessableEntity, "request.idempotency_mismatch")
}

func TestAdminDeleteInstanceRejections(t *testing.T) {
	t.Parallel()

	for _, status := range []string{"active", "paused", "terminating"} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()

			api := newAdminFixture(t, status)
			res := api.call(t, "owner", http.MethodDelete, adminDeletePath, adminKey, "")
			api.problem(t, res, http.StatusConflict, "instance.lending_not_terminated")
			api.unchanged(t)

			if got := api.audit.actions(); len(got) != 1 ||
				got[0] != "admin_delete_instance/instance.lending_not_terminated" {
				t.Fatalf("audit = %v", got)
			}
		})
	}

	t.Run("unauthenticated", func(t *testing.T) {
		t.Parallel()

		api := newAdminFixture(t, "terminated")
		res := api.call(t, "", http.MethodDelete, adminDeletePath, adminKey, "")
		api.problem(t, res, http.StatusUnauthorized, "auth.unauthenticated")
	})

	t.Run("borrower member", func(t *testing.T) {
		t.Parallel()

		api := newAdminFixture(t, "terminated")
		res := api.call(t, "alice", http.MethodDelete, adminDeletePath, adminKey, "")
		api.problem(t, res, http.StatusForbidden, "auth.owner_required")
		api.unchanged(t)

		if got := api.audit.actions(); len(got) != 1 ||
			got[0] != "authorization.denied/auth.owner_required" ||
			api.audit.events[0].Target != "vm-1" {
			t.Fatalf("denial audit = %v %+v", got, api.audit.events)
		}
	})

	t.Run("unknown instance", func(t *testing.T) {
		t.Parallel()

		api := newAdminFixture(t, "terminated")
		res := api.call(t, "owner", http.MethodDelete, "/api/v1/admin/instances/none", adminKey, "")
		api.problem(t, res, http.StatusNotFound, "instance.not_found")
	})

	t.Run("invalid key", func(t *testing.T) {
		t.Parallel()

		api := newAdminFixture(t, "terminated")
		res := api.call(t, "owner", http.MethodDelete, adminDeletePath, "short", "")
		api.problem(t, res, http.StatusUnprocessableEntity, "request.invalid_idempotency_key")
		api.unchanged(t)
	})
}

func TestAdminDeleteInterruptedCreation(t *testing.T) {
	t.Parallel()

	api := newAdminFixture(t, "terminated")
	api.store.Data.VM.Lifecycle = domain.LifecycleCreating
	api.store.Data.VM.ActiveOperationID = "operation-0"
	api.store.Data.Operations["operation-0"] = operationView("operation-0", "failed")

	res := api.call(t, "owner", http.MethodDelete, adminDeletePath, adminKey, "")
	expectVMStatus(t, res, http.StatusAccepted)

	if api.store.Data.Operations["operation-0"].Status != "canceled" ||
		api.store.Data.VM.Lifecycle != domain.LifecycleDeleting {
		t.Fatal("interrupted creation was not replaced by the deletion")
	}

	running := newAdminFixture(t, "terminated")
	running.store.Data.VM.Lifecycle = domain.LifecycleCreating
	running.store.Data.VM.ActiveOperationID = "operation-0"
	running.store.Data.Operations["operation-0"] = operationView("operation-0", "running")
	running.problem(
		t,
		running.call(t, "owner", http.MethodDelete, adminDeletePath, adminKey, ""),
		http.StatusConflict,
		"instance.state_conflict",
	)
}

func TestAdminListLendingInstances(t *testing.T) {
	t.Parallel()

	api := newAdminFixture(t, "terminated")
	res := api.call(t, "owner", http.MethodGet, adminLendingPath, "", "")
	expectVMStatus(t, res, http.StatusOK)

	var list openapi.InstanceList

	err := json.Unmarshal(res.Body.Bytes(), &list)
	if err != nil || len(list.Items) != 1 || list.Items[0].Id != "vm-1" ||
		list.Items[0].Borrower.Id != "team" || list.Items[0].LendingId != "lease" {
		t.Fatalf("unexpected list: %s", res.Body)
	}

	api.problem(
		t,
		api.call(t, "", http.MethodGet, adminLendingPath, "", ""),
		http.StatusUnauthorized,
		"auth.unauthenticated",
	)
	api.problem(
		t,
		api.call(t, "alice", http.MethodGet, adminLendingPath, "", ""),
		http.StatusForbidden,
		"auth.owner_required",
	)
	api.problem(
		t,
		api.call(t, "owner", http.MethodGet, "/api/v1/admin/lendings/none/instances", "", ""),
		http.StatusNotFound,
		"lending.not_found",
	)
}

func TestAdminInstancesWithoutStore(t *testing.T) {
	t.Parallel()

	api := newVMAPIWithServer(t, computetest.NewStore(time.Now()), httpapi.NewServer(
		httpapi.Handlers{Instances: pres.Handler{}, AdminInstances: pres.NewAdminHandler(
			app.NewAdminInstanceQueries(
				app.UnavailableInventory{},
				adminAccess{},
				fixedClock{},
				nil,
			),
			app.NewAdminDeletion(
				unavailable.Store[app.Tx]{Reason: "VM persistence is unavailable"},
				adminAccess{},
				fixedClock{},
				nil,
			),
		)},
	))

	expectVMStatus(
		t,
		api.call(t, "owner", http.MethodGet, adminLendingPath, "", ""),
		http.StatusNotImplemented,
	)
	// 台帳が未接続でも、貸し手でない利用者には 501 ではなく 403 を返す（認可が先）。
	expectVMStatus(
		t,
		api.call(t, "alice", http.MethodGet, adminLendingPath, "", ""),
		http.StatusForbidden,
	)
	expectVMStatus(
		t,
		api.call(t, "owner", http.MethodDelete, adminDeletePath, adminKey, ""),
		http.StatusNotImplemented,
	)
	expectVMStatus(
		t,
		api.call(t, "alice", http.MethodDelete, adminDeletePath, adminKey, ""),
		http.StatusForbidden,
	)
	expectVMStatus(
		t,
		api.call(t, "", http.MethodDelete, adminDeletePath, adminKey, ""),
		http.StatusUnauthorized,
	)
}
