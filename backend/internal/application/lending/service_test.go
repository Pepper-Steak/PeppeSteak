package lending_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

var errStorage = errors.New("test storage failed")

type fixture struct {
	service *app.Service
	store   *lendingtest.Store
	access  *lendingtest.Access
	clock   *lendingtest.Clock
	owner   identity.Principal
	alice   identity.Principal
	command app.CreateCommand
}

type auditCollector []identity.AuditEvent

func (a *auditCollector) Record(_ context.Context, event *identity.AuditEvent) {
	*a = append(*a, *event)
}

func newFixture() fixture {
	store := lendingtest.NewStore()
	access := &lendingtest.Access{
		Profiles: map[string]identity.MeView{
			"owner": {ID: "owner", Role: "owner"}, "alice": {ID: "alice", Role: "borrower"},
			"bob": {ID: "bob", Role: "borrower"}, "owner2": {ID: "owner2", Role: "owner"},
		},
		Borrowers: map[string]identity.BorrowerReference{
			"alice": {UserID: "alice"}, "bob": {UserID: "bob"}, "lab": {OrganizationID: "lab"},
		},
		Memberships: map[string][]lendingtest.Membership{},
	}
	clock := &lendingtest.Clock{Time: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)}

	return fixture{
		service: app.NewService(
			store,
			access,
			clock,
			&lendingtest.IDs{},
			nil,
		),
		store:  store,
		access: access,
		clock:  clock,
		owner: identity.Principal{
			UserID: "owner",
			Role:   "owner",
		},
		alice: identity.Principal{UserID: "alice", Role: "borrower"},
		command: app.CreateCommand{
			BorrowerID: "alice",
			ExpiresAt:  clock.Time.Add(time.Hour),
			Limits: app.ResourcesView{
				CPUCores:        2,
				MemoryMiB:       2048,
				StorageGiB:      20,
				InstanceCount:   2,
				PublicNameCount: 1,
			},
		},
	}
}

func create(t *testing.T, env *fixture) app.View {
	t.Helper()

	view, err := env.service.Create(t.Context(), env.owner, env.command)
	if err != nil {
		t.Fatal(err)
	}

	return view
}

func assertCode(t *testing.T, err error, code string) {
	t.Helper()

	appErr, ok := apperror.As(err)
	if !ok || appErr.Code != code {
		t.Fatalf("error = %v, want %s", err, code)
	}
}

func setStatus(t *testing.T, env *fixture, id string, status domain.Status) {
	t.Helper()

	loan := env.store.Lendings[domain.ID(id)]

	stored, err := domain.Restore(
		loan.ID(),
		loan.Borrower(),
		loan.ExpiresAt(),
		loan.Limits(),
		status,
		loan.Version(),
	)
	if err != nil {
		t.Fatal(err)
	}

	env.store.Lendings[loan.ID()] = stored
}

func TestCreateAndRead(t *testing.T) {
	t.Parallel()

	env := newFixture()

	view := create(t, &env)
	if view.Status != "active" || view.BorrowerID != "alice" || view.Limits != env.command.Limits ||
		view.Usage != (app.ResourcesView{}) {
		t.Fatalf("created = %+v", view)
	}

	if len(env.store.Receipts) != 0 {
		t.Fatal("create registered operation")
	}

	usage, err := domain.NewResources(1, 1024, 10, 1, 1)
	if err != nil {
		t.Fatal(err)
	}

	env.store.Usages[domain.ID(view.ID)] = usage

	got, err := env.service.GetMine(t.Context(), env.alice)
	if err != nil || got.ID != view.ID || got.Usage.CPUCores != 1 ||
		got.Usage.PublicNameCount != 1 {
		t.Fatalf("mine = %+v, %v", got, err)
	}

	got, err = env.service.Get(t.Context(), env.owner, view.ID)
	if err != nil || got.ID != view.ID {
		t.Fatalf("detail = %+v, %v", got, err)
	}

	list, err := env.service.List(t.Context(), env.owner)
	if err != nil || len(list) != 1 || list[0].ID != view.ID {
		t.Fatalf("list = %+v, %v", list, err)
	}
}

func TestCreateAuditUsesPersistableReason(t *testing.T) {
	t.Parallel()

	env := newFixture()

	var events auditCollector

	env.service = app.NewService(env.store, env.access, env.clock, &lendingtest.IDs{}, &events)

	_, err := env.service.Create(t.Context(), env.owner, env.command)
	if err != nil {
		t.Fatal(err)
	}

	if len(events) != 1 || events[0].Reason != "normal" {
		t.Fatalf("audit events = %+v", events)
	}
}

func TestCreateValidation(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		edit func(*fixture)
		code string
	}{
		{name: "empty borrower", edit: func(f *fixture) { f.command.BorrowerID = " " }, code: "lending.invalid_borrower"},
		{name: "unknown borrower", edit: func(f *fixture) { f.command.BorrowerID = "unknown" }, code: "borrower.not_found"},
		{name: "expiry", edit: func(f *fixture) { f.command.ExpiresAt = f.clock.Time }, code: "lending.invalid_expiry"},
		{name: "zero cpu", edit: func(f *fixture) { f.command.Limits.CPUCores = 0 }, code: "lending.invalid_limits"},
		{
			name: "negative names",
			edit: func(f *fixture) { f.command.Limits.PublicNameCount = -1 },
			code: "lending.invalid_limits",
		},
		{
			name: "invalid identity reference",
			edit: func(f *fixture) { f.access.Borrowers["alice"] = identity.BorrowerReference{} },
			code: "lending.invalid_borrower",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env := newFixture()
			test.edit(&env)
			_, err := env.service.Create(t.Context(), env.owner, env.command)
			assertCode(t, err, test.code)

			if len(env.store.Lendings) != 0 {
				t.Fatal("invalid lending saved")
			}
		})
	}
}

func TestDuplicateUnfinishedLending(t *testing.T) {
	t.Parallel()

	for _, status := range []domain.Status{domain.Active, domain.Paused, domain.Terminating, domain.Terminated} {
		t.Run(status.String(), func(t *testing.T) {
			t.Parallel()

			env := newFixture()
			view := create(t, &env)
			setStatus(t, &env, view.ID, status)
			env.clock.Time = view.ExpiresAt
			env.command.ExpiresAt = env.clock.Time.Add(time.Hour)

			_, err := env.service.Create(t.Context(), env.owner, env.command)
			if status == domain.Terminated {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				assertCode(t, err, "lending.already_exists")
			}
		})
	}
}

func TestMyLendingMembershipAndSelection(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name          string
		personal      bool
		organization  bool
		member        bool
		expiredMember bool
		terminated    bool
		code          string
	}{
		{name: "none", code: "lending.not_found"},
		{name: "personal", personal: true},
		{name: "organization", organization: true, member: true},
		{name: "outsider", organization: true, code: "lending.not_found"},
		{name: "expired membership", organization: true, member: true, expiredMember: true, code: "lending.not_found"},
		{name: "both", personal: true, organization: true, member: true, code: "lending.multiple_matches"},
		{name: "terminated", personal: true, terminated: true, code: "lending.not_found"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env := newFixture()
			if test.personal {
				view := create(t, &env)
				if test.terminated {
					setStatus(t, &env, view.ID, domain.Terminated)
				}
			}

			if test.organization {
				env.command.BorrowerID = "lab"
				create(t, &env)
			}

			if test.member {
				until := env.clock.Time.Add(time.Hour)
				if test.expiredMember {
					until = env.clock.Time
				}

				env.access.Memberships["alice"] = []lendingtest.Membership{
					{OrganizationID: "lab", ValidUntil: until},
					{OrganizationID: "lab", ValidUntil: until},
				}
			}

			view, err := env.service.GetMine(t.Context(), env.alice)
			if test.code != "" {
				assertCode(t, err, test.code)
			} else if err != nil || view.ID == "" {
				t.Fatalf("view = %+v, %v", view, err)
			}
		})
	}
}

func TestMyLendingIncludesPausedTerminatingAndExpired(t *testing.T) {
	t.Parallel()

	for _, status := range []domain.Status{domain.Active, domain.Paused, domain.Terminating} {
		t.Run(status.String(), func(t *testing.T) {
			t.Parallel()

			env := newFixture()
			view := create(t, &env)
			setStatus(t, &env, view.ID, status)
			env.clock.Time = view.ExpiresAt

			got, err := env.service.GetMine(t.Context(), env.alice)
			if err != nil || got.ID != view.ID {
				t.Fatalf("mine = %+v, %v", got, err)
			}
		})
	}
}

func TestAuthorizationEveryUseCase(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		caller identity.Principal
		code   string
	}{
		{name: "empty", code: "auth.unauthenticated"},
		{name: "deleted", caller: identity.Principal{UserID: "deleted", Role: "owner"}, code: "auth.unauthenticated"},
		{
			name: "borrower forged role",
			caller: identity.Principal{
				UserID: "alice",
				Role:   "owner",
			},
			code: "auth.owner_required",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env := newFixture()

			for _, call := range []func() error{
				func() error {
					_, err := env.service.List(t.Context(), test.caller)

					return err
				},
				func() error {
					_, err := env.service.Get(t.Context(), test.caller, "missing")

					return err
				},
				func() error {
					_, err := env.service.Create(t.Context(), test.caller, env.command)

					return err
				},
				func() error {
					_, err := env.service.Change(t.Context(), test.caller, "missing", "test-key", app.Pause)

					return err
				},
				func() error {
					_, err := env.service.Change(t.Context(), test.caller, "missing", "test-key", app.Resume)

					return err
				},
				func() error {
					_, err := env.service.Change(t.Context(), test.caller, "missing", "test-key", app.Terminate)

					return err
				},
			} {
				assertCode(t, call(), test.code)
			}
		})
	}
}

func TestOperationReplayAndConflict(t *testing.T) {
	t.Parallel()

	env := newFixture()
	view := create(t, &env)

	first, err := env.service.Change(t.Context(), env.owner, view.ID, "pause-key", app.Pause)
	if err != nil || first.Status != "pending" || first.TargetID != view.ID ||
		first.Kind != "pause_lending" {
		t.Fatalf("operation = %+v, %v", first, err)
	}

	if env.store.Lendings[domain.ID(view.ID)].Status() != domain.Paused {
		t.Fatal("state was not saved")
	}

	// Worker による完了と後続の状態変更後も、受付時の応答を返す。
	env.store.Busy[domain.ID(view.ID)] = false
	setStatus(t, &env, view.ID, domain.Terminated)
	env.clock.Time = view.ExpiresAt.Add(time.Hour)

	replayed, err := env.service.Change(t.Context(), env.owner, view.ID, "pause-key", app.Pause)
	if err != nil || replayed != first || len(env.store.Receipts) != 1 {
		t.Fatalf("replay = %+v, %v", replayed, err)
	}

	for _, test := range []struct {
		id     string
		action app.Action
	}{{id: view.ID, action: app.Resume}, {id: "other", action: app.Pause}} {
		_, err = env.service.Change(t.Context(), env.owner, test.id, "pause-key", test.action)
		assertCode(t, err, "request.idempotency_mismatch")
	}

	env.access.Profiles["owner"] = identity.MeView{ID: "owner", Role: "borrower"}
	_, err = env.service.Change(t.Context(), env.owner, view.ID, "pause-key", app.Pause)
	assertCode(t, err, "auth.owner_required")
}

func TestOperationStatesAndKeys(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		state   domain.Status
		action  app.Action
		key     string
		expired bool
		busy    bool
		code    string
	}{
		{name: "pause", state: domain.Active, action: app.Pause, key: "12345678"},
		{name: "resume", state: domain.Paused, action: app.Resume, key: strings.Repeat("x", 128)},
		{name: "terminate expired", state: domain.Paused, action: app.Terminate, key: "12345678", expired: true},
		{
			name:    "expired resume",
			state:   domain.Paused,
			action:  app.Resume,
			key:     "12345678",
			expired: true,
			code:    "lending.expired",
		},
		{
			name:   "invalid transition",
			state:  domain.Active,
			action: app.Resume,
			key:    "12345678",
			code:   "lending.invalid_transition",
		},
		{
			name:   "busy",
			state:  domain.Paused,
			action: app.Resume,
			key:    "12345678",
			busy:   true,
			code:   "lending.operation_in_progress",
		},
		{name: "short key", state: domain.Active, action: app.Pause, key: "1234567", code: "request.invalid_idempotency_key"},
		{
			name:   "long key",
			state:  domain.Active,
			action: app.Pause,
			key:    strings.Repeat("x", 129),
			code:   "request.invalid_idempotency_key",
		},
		{name: "unknown action", state: domain.Active, action: "invalid", key: "12345678", code: "lending.invalid_action"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env := newFixture()
			view := create(t, &env)
			setStatus(t, &env, view.ID, test.state)

			env.store.Busy[domain.ID(view.ID)] = test.busy
			if test.expired {
				env.clock.Time = view.ExpiresAt
			}

			operation, err := env.service.Change(
				t.Context(),
				env.owner,
				view.ID,
				test.key,
				test.action,
			)
			if test.code != "" {
				assertCode(t, err, test.code)
			} else if err != nil || operation.ID == "" {
				t.Fatalf("operation = %+v, %v", operation, err)
			}
		})
	}
}

func TestTransactionRollbackAndRetry(t *testing.T) {
	t.Parallel()

	for _, stage := range []string{"find", "pending", "find_receipt", "save", "receipt", "commit"} {
		for _, failure := range []error{errStorage, domain.ErrVersionConflict} {
			t.Run(stage+"/"+failure.Error(), func(t *testing.T) {
				t.Parallel()

				env := newFixture()
				view := create(t, &env)
				env.store.FailAt, env.store.Failure, env.store.FailuresLeft = stage, failure, 3

				_, err := env.service.Change(
					t.Context(),
					env.owner,
					view.ID,
					"pause-key",
					app.Pause,
				)
				if errors.Is(failure, domain.ErrVersionConflict) {
					assertCode(t, err, "request.concurrent_update")
				} else if !errors.Is(err, failure) {
					t.Fatalf("error = %v", err)
				}

				if env.store.Lendings[domain.ID(view.ID)].Status() != domain.Active ||
					len(env.store.Receipts) != 0 ||
					env.store.Busy[domain.ID(view.ID)] {
					t.Fatal("partial changes committed")
				}
			})
		}
	}
}

func TestRetryRevalidates(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		edit func(*fixture, string)
		code string
	}{
		{name: "success", edit: func(*fixture, string) {}},
		{name: "expiry", edit: func(f *fixture, _ string) { f.clock.Time = f.command.ExpiresAt }, code: "lending.expired"},
		{name: "role", edit: func(f *fixture, _ string) {
			f.access.Profiles["owner"] = identity.MeView{ID: "owner", Role: "borrower"}
		}, code: "auth.owner_required"},
		{
			name: "state",
			edit: func(f *fixture, id string) { setStatus(t, f, id, domain.Terminating) },
			code: "lending.invalid_transition",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env := newFixture()
			view := create(t, &env)
			env.store.FailAt, env.store.Failure, env.store.FailuresLeft = "commit", domain.ErrVersionConflict, 1
			env.store.OnFailure = func() { test.edit(&env, view.ID) }

			operation, err := env.service.Change(
				t.Context(),
				env.owner,
				view.ID,
				"pause-key",
				app.Pause,
			)
			if test.code != "" {
				assertCode(t, err, test.code)
			} else if err != nil || operation.ID == "" || len(env.store.Receipts) != 1 {
				t.Fatalf("retry = %+v, %v", operation, err)
			}
		})
	}
}

func TestConcurrentCreateAndReplay(t *testing.T) {
	t.Parallel()

	env := newFixture()

	const count = 12

	results := make(chan error, count)

	var group sync.WaitGroup
	for range count {
		group.Go(
			func() { _, err := env.service.Create(t.Context(), env.owner, env.command); results <- err },
		)
	}

	group.Wait()
	close(results)

	successes := 0

	for err := range results {
		if err == nil {
			successes++
		} else {
			assertCode(t, err, "lending.already_exists")
		}
	}

	if successes != 1 || len(env.store.Lendings) != 1 {
		t.Fatalf("created %d lendings", successes)
	}

	view, err := env.service.GetMine(t.Context(), env.alice)
	if err != nil {
		t.Fatal(err)
	}

	operations := make(chan app.OperationView, count)
	for range count {
		group.Go(func() {
			operation, changeErr := env.service.Change(
				t.Context(),
				env.owner,
				view.ID,
				"same-key",
				app.Pause,
			)
			if changeErr != nil {
				t.Error(changeErr)
			}

			operations <- operation
		})
	}

	group.Wait()
	close(operations)

	var first app.OperationView
	for operation := range operations {
		if first.ID == "" {
			first = operation
		}

		if operation != first {
			t.Errorf("responses differ: %+v / %+v", first, operation)
		}
	}

	if len(env.store.Receipts) != 1 {
		t.Fatal("duplicate operations")
	}
}

func TestKeyScopeAndConcurrentDifferentKeys(t *testing.T) {
	t.Parallel()

	env := newFixture()
	first := create(t, &env)
	env.command.BorrowerID = "bob"
	second := create(t, &env)

	_, err := env.service.Change(t.Context(), env.owner, first.ID, "same-key", app.Pause)
	if err != nil {
		t.Fatal(err)
	}

	_, err = env.service.Change(
		t.Context(),
		identity.Principal{UserID: "owner2"},
		second.ID,
		"same-key",
		app.Pause,
	)
	if err != nil {
		t.Fatal(err)
	}

	env.store.Busy[domain.ID(first.ID)] = false

	const count = 8

	results := make(chan error, count)

	var group sync.WaitGroup
	for index := range count {
		group.Go(func() {
			_, changeErr := env.service.Change(
				t.Context(),
				env.owner,
				first.ID,
				fmt.Sprintf("resume-%d", index),
				app.Resume,
			)
			results <- changeErr
		})
	}

	group.Wait()
	close(results)

	successes := 0

	for changeErr := range results {
		if changeErr == nil {
			successes++
		} else {
			assertCode(t, changeErr, "lending.operation_in_progress")
		}
	}

	if successes != 1 {
		t.Fatalf("accepted %d concurrent changes", successes)
	}
}

func TestReadAndCreateStorageErrors(t *testing.T) {
	t.Parallel()

	for _, stage := range []string{"list", "usage", "add", "commit"} {
		t.Run(stage, func(t *testing.T) {
			t.Parallel()

			env := newFixture()
			create(t, &env)
			env.store.FailAt, env.store.Failure, env.store.FailuresLeft = stage, errStorage, 1

			var err error

			if stage == "add" || stage == "commit" {
				env.command.BorrowerID = "bob"
				_, err = env.service.Create(t.Context(), env.owner, env.command)
			} else {
				_, err = env.service.GetMine(t.Context(), env.alice)
			}

			if !errors.Is(err, errStorage) || len(env.store.Lendings) != 1 {
				t.Fatalf("error = %v, saved = %d", err, len(env.store.Lendings))
			}
		})
	}
}

func TestMissingAndCanceled(t *testing.T) {
	t.Parallel()

	env := newFixture()
	_, err := env.service.Get(t.Context(), env.owner, "missing")
	assertCode(t, err, "lending.not_found")
	_, err = env.service.Change(t.Context(), env.owner, "missing", "test-key", app.Terminate)
	assertCode(t, err, "lending.not_found")
	_, err = env.service.GetMine(t.Context(), identity.Principal{})
	assertCode(t, err, "auth.unauthenticated")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = env.service.Create(ctx, env.owner, env.command)
	if !errors.Is(err, context.Canceled) || len(env.store.Lendings) != 0 {
		t.Fatalf("canceled = %v", err)
	}
}
