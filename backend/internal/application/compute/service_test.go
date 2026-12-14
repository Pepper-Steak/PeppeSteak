package compute_test

import (
	"context"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute/computetest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
)

func newInstanceService(store *computetest.Store) *compute.Service {
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

	return compute.NewService(store, appclock.Func(func() time.Time { return now }))
}

func newInstanceStore() *computetest.Store {
	return computetest.NewStore(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC))
}

func createCommand(key string) compute.CreateInstanceCommand {
	return compute.CreateInstanceCommand{
		BorrowerID:       "team",
		IdempotencyKey:   key,
		Name:             "demo",
		TemplateID:       "linux",
		SizeID:           "size",
		KeyLookupEnabled: false,
	}
}

func member(id string) appactor.Principal {
	return appactor.Principal{UserID: id, Role: "borrower"}
}

func TestCreateInstanceAcceptsOnceForTheSameKey(t *testing.T) {
	t.Parallel()

	store := newInstanceStore()
	service := newInstanceService(store)

	first, err := service.CreateInstance(t.Context(), member("alice"), createCommand("create-key"))
	if err != nil {
		t.Fatal(err)
	}

	if first.Kind != compute.Create || first.Status != processmanager.StatusPending ||
		first.TargetType != processmanager.TargetInstance || store.Data.VM.ID != first.TargetID {
		t.Fatalf("operation = %+v, saved VM = %s", first, store.Data.VM.ID)
	}

	again, err := service.CreateInstance(t.Context(), member("alice"), createCommand("create-key"))
	if err != nil || again.ID != first.ID {
		t.Fatalf("replay = %+v, %v, want operation %s", again, err, first.ID)
	}

	if store.Data.Reserved != 1 || len(store.Data.Receipts) != 1 {
		t.Fatalf(
			"reserved %d times with %d receipts, want once",
			store.Data.Reserved,
			len(store.Data.Receipts),
		)
	}

	changed := createCommand("create-key")
	changed.Name = "other"

	_, err = service.CreateInstance(t.Context(), member("alice"), changed)
	requireCode(t, err, apperror.KindInvalid, apperror.CodeIdempotencyMismatch)
}

func TestCreateInstanceRejections(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		caller  string
		key     string
		prepare func(*computetest.Store)
		kind    apperror.Kind
		code    string
	}{
		{
			name: "invalid key", caller: "alice", key: "short",
			prepare: func(*computetest.Store) {},
			kind:    apperror.KindInvalid, code: "request.invalid_idempotency_key",
		},
		{
			name: "not a member", caller: "carol", key: "create-key",
			prepare: func(*computetest.Store) {},
			kind:    apperror.KindNotFound, code: apperror.CodeBorrowerNotFound,
		},
		{
			name: "lending paused", caller: "alice", key: "create-key",
			prepare: func(store *computetest.Store) { store.Data.ActiveLease.Status = "paused" },
			kind:    apperror.KindConflict, code: apperror.CodeLendingInactive,
		},
		{
			name: "conflicts exhausted", caller: "alice", key: "create-key",
			prepare: func(store *computetest.Store) { store.Conflicts = 3 },
			kind:    apperror.KindConflict, code: "request.concurrent_update",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			store := newInstanceStore()
			test.prepare(store)

			_, err := newInstanceService(store).
				CreateInstance(t.Context(), member(test.caller), createCommand(test.key))
			requireCode(t, err, test.kind, test.code)

			if store.Data.VM.ID != "" || store.Data.Reserved != 0 || len(store.Data.Receipts) != 0 {
				t.Fatal("a rejected request must not save anything")
			}
		})
	}
}

// 競合で取り消した試行の予約は残らず、読み直した試行だけが保存される。
func TestCreateInstanceRetriesAfterConflict(t *testing.T) {
	t.Parallel()

	store := newInstanceStore()
	store.Conflicts = 2

	operation, err := newInstanceService(store).
		CreateInstance(t.Context(), member("bob"), createCommand("create-key"))
	if err != nil {
		t.Fatal(err)
	}

	if store.Conflicts != 0 || store.Data.Reserved != 1 || store.Data.VM.ID != operation.TargetID {
		t.Fatalf(
			"conflicts left %d, reserved %d, VM %s",
			store.Conflicts,
			store.Data.Reserved,
			store.Data.VM.ID,
		)
	}
}

func TestSetKeyLookupHidesOtherBorrowersInstances(t *testing.T) {
	t.Parallel()

	store := newInstanceStore()
	service := newInstanceService(store)

	operation, err := service.CreateInstance(
		t.Context(),
		member("alice"),
		createCommand("create-key"),
	)
	if err != nil {
		t.Fatal(err)
	}

	command := compute.SetKeyLookupCommand{InstanceID: operation.TargetID, Enabled: true}

	_, err = service.SetKeyLookup(t.Context(), member("carol"), command)
	requireCode(t, err, apperror.KindNotFound, apperror.CodeInstanceNotFound)

	view, err := service.SetKeyLookup(t.Context(), member("bob"), command)
	if err != nil || !view.KeyLookupEnabled {
		t.Fatalf("view = %+v, %v", view, err)
	}
}

type lenderSet map[string]bool

func (l lenderSet) IsLender(_ context.Context, caller appactor.Principal) (bool, error) {
	return l[caller.UserID], nil
}

func TestAdminDeletionChecksKeyAndLenderBeforeTheStore(t *testing.T) {
	t.Parallel()

	store := newInstanceStore()

	operation, err := newInstanceService(store).
		CreateInstance(t.Context(), member("alice"), createCommand("create-key"))
	if err != nil {
		t.Fatal(err)
	}

	deletion := compute.NewAdminDeletion(
		store,
		lenderSet{"owner": true},
		appclock.Func(time.Now),
		nil,
	)

	_, err = deletion.Delete(t.Context(), member("owner"), operation.TargetID, "short")
	requireCode(t, err, apperror.KindInvalid, "request.invalid_idempotency_key")

	_, err = deletion.Delete(t.Context(), member("alice"), operation.TargetID, "delete-key")
	requireCode(t, err, apperror.KindForbidden, apperror.CodeAuthOwnerRequired)

	if len(store.Data.Receipts) != 1 {
		t.Fatalf("receipts = %d, want only the creation", len(store.Data.Receipts))
	}
}
