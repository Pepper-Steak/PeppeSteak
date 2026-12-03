package lending_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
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
			Borrower:  individual("alice"),
			ExpiresAt: clock.Time.Add(time.Hour),
			Limits: app.ResourcesData{
				CPUCores:        2,
				MemoryMiB:       2048,
				StorageGiB:      20,
				InstanceCount:   2,
				PublicNameCount: 1,
			},
		},
	}
}

func individual(id string) app.BorrowerData {
	return app.BorrowerData{Kind: identity.BorrowerKindUser, ID: id}
}

func organization(id string) app.BorrowerData {
	return app.BorrowerData{Kind: identity.BorrowerKindOrganization, ID: id}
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
	if view.Status != "active" || view.Borrower != individual("alice") ||
		view.Limits != env.command.Limits ||
		view.Usage != (app.ResourcesData{}) {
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

	got, err := env.service.GetForBorrower(t.Context(), env.alice, "alice")
	if err != nil || got.ID != view.ID || got.Usage.CPUCores != 1 ||
		got.Usage.PublicNameCount != 1 {
		t.Fatalf("borrower lending = %+v, %v", got, err)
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
		{name: "empty borrower", edit: func(f *fixture) { f.command.Borrower.ID = " " }, code: "lending.invalid_borrower"},
		{name: "unknown kind", edit: func(f *fixture) { f.command.Borrower.Kind = "team" }, code: "lending.invalid_borrower"},
		{name: "unknown borrower", edit: func(f *fixture) { f.command.Borrower.ID = "unknown" }, code: "borrower.not_found"},
		{
			name: "user as organization",
			edit: func(f *fixture) { f.command.Borrower = organization("alice") },
			code: "borrower.not_found",
		},
		{name: "expiry", edit: func(f *fixture) { f.command.ExpiresAt = f.clock.Time }, code: "lending.invalid_expiry"},
		{name: "zero cpu", edit: func(f *fixture) { f.command.Limits.CPUCores = 0 }, code: "lending.invalid_limits"},
		{
			name: "negative names",
			edit: func(f *fixture) { f.command.Limits.PublicNameCount = -1 },
			code: "lending.invalid_limits",
		},
		{
			name: "unregistered identity reference",
			edit: func(f *fixture) { f.access.Borrowers["alice"] = identity.BorrowerReference{} },
			code: "borrower.not_found",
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

func TestBorrowerLendingMembershipAndSelection(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name          string
		borrowerID    string
		personal      bool
		organization  bool
		member        bool
		expiredMember bool
		terminated    bool
		code          string
	}{
		{name: "none", borrowerID: "alice", code: "lending.not_found"},
		{name: "personal", borrowerID: "alice", personal: true},
		{name: "organization", borrowerID: "lab", organization: true, member: true},
		{name: "member without lending", borrowerID: "lab", member: true, code: "lending.not_found"},
		{name: "outsider", borrowerID: "lab", organization: true, code: "borrower.not_found"},
		{
			name:       "expired membership",
			borrowerID: "lab", organization: true, member: true, expiredMember: true,
			code: "borrower.not_found",
		},
		{name: "both, personal", borrowerID: "alice", personal: true, organization: true, member: true},
		{name: "both, organization", borrowerID: "lab", personal: true, organization: true, member: true},
		{name: "terminated", borrowerID: "alice", personal: true, terminated: true, code: "lending.not_found"},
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
				env.command.Borrower = organization("lab")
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

			view, err := env.service.GetForBorrower(t.Context(), env.alice, test.borrowerID)
			if test.code != "" {
				assertCode(t, err, test.code)

				return
			}

			if err != nil || view.Borrower.ID != test.borrowerID {
				t.Fatalf("view = %+v, %v", view, err)
			}
		})
	}
}

func TestBorrowerLendingRejectsOtherBorrowers(t *testing.T) {
	t.Parallel()

	env := newFixture()
	env.command.Borrower = individual("bob")
	create(t, &env)

	for _, caller := range []identity.Principal{env.alice, env.owner} {
		_, err := env.service.GetForBorrower(t.Context(), caller, "bob")
		assertCode(t, err, "borrower.not_found")
	}

	bob := identity.Principal{UserID: "bob", Role: "borrower"}

	view, err := env.service.GetForBorrower(t.Context(), bob, "bob")
	if err != nil || view.Borrower != individual("bob") {
		t.Fatalf("own lending = %+v, %v", view, err)
	}
}

func TestBorrowerLendingIncludesPausedTerminatingAndExpired(t *testing.T) {
	t.Parallel()

	for _, status := range []domain.Status{domain.Active, domain.Paused, domain.Terminating} {
		t.Run(status.String(), func(t *testing.T) {
			t.Parallel()

			env := newFixture()
			view := create(t, &env)
			setStatus(t, &env, view.ID, status)
			env.clock.Time = view.ExpiresAt

			got, err := env.service.GetForBorrower(t.Context(), env.alice, "alice")
			if err != nil || got.ID != view.ID {
				t.Fatalf("borrower lending = %+v, %v", got, err)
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
					_, err := env.service.RequestStateChange(t.Context(), test.caller, "missing", "test-key", app.Pause)

					return err
				},
				func() error {
					_, err := env.service.RequestStateChange(t.Context(), test.caller, "missing", "test-key", app.Resume)

					return err
				},
				func() error {
					_, err := env.service.RequestStateChange(t.Context(), test.caller, "missing", "test-key", app.Terminate)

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

	first, err := env.service.RequestStateChange(
		t.Context(),
		env.owner,
		view.ID,
		"pause-key",
		app.Pause,
	)
	if err != nil {
		t.Fatal(err)
	}

	want := app.OperationView{
		ID: first.ID, Kind: "pause_lending", TargetType: "lending", TargetID: view.ID,
		Borrower: individual("alice"), LendingID: view.ID, RequestedBy: "owner", Status: "pending",
		Steps: []app.OperationStepView{
			{Name: "remove_routes", Status: "pending"},
			{Name: "block_bastion", Status: "pending"},
			{Name: "power_off_instances", Status: "pending"},
		},
		CreatedAt: env.clock.Time, UpdatedAt: env.clock.Time,
	}
	if first.ID == "" || !reflect.DeepEqual(first, want) {
		t.Fatalf("operation = %+v, want %+v", first, want)
	}

	if env.store.Lendings[domain.ID(view.ID)].Status() != domain.Paused {
		t.Fatal("state was not saved")
	}

	// Worker による完了と後続の状態変更後も、受付時の応答を返す。
	env.store.Busy[domain.ID(view.ID)] = false
	setStatus(t, &env, view.ID, domain.Terminated)
	env.clock.Time = view.ExpiresAt.Add(time.Hour)

	replayed, err := env.service.RequestStateChange(
		t.Context(),
		env.owner,
		view.ID,
		"pause-key",
		app.Pause,
	)
	if err != nil || !reflect.DeepEqual(replayed, first) || len(env.store.Receipts) != 1 {
		t.Fatalf("replay = %+v, %v", replayed, err)
	}

	for _, test := range []struct {
		id     string
		action app.Action
	}{{id: view.ID, action: app.Resume}, {id: "other", action: app.Pause}} {
		_, err = env.service.RequestStateChange(
			t.Context(),
			env.owner,
			test.id,
			"pause-key",
			test.action,
		)
		assertCode(t, err, "request.idempotency_mismatch")
	}

	env.access.Profiles["owner"] = identity.MeView{ID: "owner", Role: "borrower"}
	_, err = env.service.RequestStateChange(t.Context(), env.owner, view.ID, "pause-key", app.Pause)
	assertCode(t, err, "auth.owner_required")
}

func TestOperationStepsFollowKind(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		action app.Action
		paused bool
		steps  []string
	}{
		{action: app.Pause, steps: []string{"remove_routes", "block_bastion", "power_off_instances"}},
		{action: app.Resume, paused: true, steps: []string{"restore_power", "restore_routes", "allow_bastion"}},
		{
			action: app.Terminate,
			steps: []string{
				"remove_routes", "delete_dns_records", "block_bastion",
				"power_off_instances", "start_cooldown",
			},
		},
	} {
		t.Run(string(test.action), func(t *testing.T) {
			t.Parallel()

			env := newFixture()
			view := create(t, &env)

			if test.paused {
				setStatus(t, &env, view.ID, domain.Paused)
			}

			operation, err := env.service.RequestStateChange(
				t.Context(),
				env.owner,
				view.ID,
				"steps-key",
				test.action,
			)
			if err != nil {
				t.Fatal(err)
			}

			names := make([]string, 0, len(operation.Steps))
			for _, step := range operation.Steps {
				if step.Status != "pending" {
					t.Fatalf("step = %+v", step)
				}

				names = append(names, step.Name)
			}

			if !reflect.DeepEqual(names, test.steps) {
				t.Fatalf("steps = %v, want %v", names, test.steps)
			}
		})
	}
}

func TestOperationVisibleToBorrowerAndOwner(t *testing.T) {
	t.Parallel()

	env := newFixture()
	personal := create(t, &env)
	env.command.Borrower = organization("lab")
	shared := create(t, &env)

	personalOperation, err := env.service.RequestStateChange(
		t.Context(),
		env.owner,
		personal.ID,
		"personal-key",
		app.Pause,
	)
	if err != nil {
		t.Fatal(err)
	}

	sharedOperation, err := env.service.RequestStateChange(
		t.Context(),
		env.owner,
		shared.ID,
		"shared-key",
		app.Pause,
	)
	if err != nil {
		t.Fatal(err)
	}

	bob := identity.Principal{UserID: "bob", Role: "borrower"}
	env.access.Memberships["bob"] = []lendingtest.Membership{
		{OrganizationID: "lab", ValidUntil: env.clock.Time.Add(time.Hour)},
	}

	for _, test := range []struct {
		name   string
		caller identity.Principal
		id     string
		code   string
	}{
		{name: "owner", caller: env.owner, id: personalOperation.ID},
		{name: "borrower", caller: env.alice, id: personalOperation.ID},
		{name: "other borrower", caller: bob, id: personalOperation.ID, code: "operation.not_found"},
		{name: "member", caller: bob, id: sharedOperation.ID},
		{name: "non-member", caller: env.alice, id: sharedOperation.ID, code: "operation.not_found"},
		{name: "missing", caller: env.owner, id: "missing", code: "operation.not_found"},
		{name: "unauthenticated", id: personalOperation.ID, code: "auth.unauthenticated"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, getErr := env.service.GetOperation(t.Context(), test.caller, test.id)
			if test.code != "" {
				assertCode(t, getErr, test.code)

				return
			}

			if getErr != nil || got.ID != test.id || got.RequestedBy != "owner" {
				t.Fatalf("operation = %+v, %v", got, getErr)
			}
		})
	}
}

func TestOperationHiddenWhenUserIDMatchesOrganizationID(t *testing.T) {
	t.Parallel()

	env := newFixture()
	env.access.Borrowers["alice"] = identity.BorrowerReference{OrganizationID: "alice"}
	env.command.Borrower = organization("alice")
	shared := create(t, &env)

	operation, err := env.service.RequestStateChange(
		t.Context(),
		env.owner,
		shared.ID,
		"collision-key",
		app.Pause,
	)
	if err != nil {
		t.Fatal(err)
	}

	// 利用者 alice は、同じ ID を持つ組織のメンバーではない。
	_, err = env.service.GetOperation(t.Context(), env.alice, operation.ID)
	assertCode(t, err, "operation.not_found")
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

			operation, err := env.service.RequestStateChange(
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

				_, err := env.service.RequestStateChange(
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

			operation, err := env.service.RequestStateChange(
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

	view, err := env.service.GetForBorrower(t.Context(), env.alice, "alice")
	if err != nil {
		t.Fatal(err)
	}

	operations := make(chan app.OperationView, count)
	for range count {
		group.Go(func() {
			operation, changeErr := env.service.RequestStateChange(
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

		if !reflect.DeepEqual(operation, first) {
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
	env.command.Borrower = individual("bob")
	second := create(t, &env)

	_, err := env.service.RequestStateChange(
		t.Context(),
		env.owner,
		first.ID,
		"same-key",
		app.Pause,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = env.service.RequestStateChange(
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
			_, changeErr := env.service.RequestStateChange(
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
				env.command.Borrower = individual("bob")
				_, err = env.service.Create(t.Context(), env.owner, env.command)
			} else {
				_, err = env.service.GetForBorrower(t.Context(), env.alice, "alice")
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
	_, err = env.service.RequestStateChange(
		t.Context(),
		env.owner,
		"missing",
		"test-key",
		app.Terminate,
	)
	assertCode(t, err, "lending.not_found")
	_, err = env.service.GetForBorrower(t.Context(), identity.Principal{}, "alice")
	assertCode(t, err, "auth.unauthenticated")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = env.service.Create(ctx, env.owner, env.command)
	if !errors.Is(err, context.Canceled) || len(env.store.Lendings) != 0 {
		t.Fatalf("canceled = %v", err)
	}
}
