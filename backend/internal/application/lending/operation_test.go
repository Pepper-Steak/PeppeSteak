package lending_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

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

	want := processmanager.OperationView{
		ID: first.ID, Kind: "pause_lending", TargetType: "lending", TargetID: view.ID,
		Borrower: individual("alice"), LendingID: view.ID, RequestedBy: "owner", Status: "pending",
		Steps: []processmanager.OperationStepView{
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

	for _, testCase := range []struct {
		name   string
		id     string
		action app.Action
	}{
		{name: "different action", action: app.Resume},
		{name: "different lending", id: "other", action: app.Pause},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			caseEnv := newFixture()
			caseView := create(t, &caseEnv)

			_, initialErr := caseEnv.service.RequestStateChange(
				t.Context(),
				caseEnv.owner,
				caseView.ID,
				"pause-key",
				app.Pause,
			)
			if initialErr != nil {
				t.Fatal(initialErr)
			}

			id := testCase.id
			if id == "" {
				id = caseView.ID
			}

			_, mismatchErr := caseEnv.service.RequestStateChange(
				t.Context(),
				caseEnv.owner,
				id,
				"pause-key",
				testCase.action,
			)
			assertCode(t, mismatchErr, "request.idempotency_mismatch")
		})
	}

	env.access.Roles["owner"] = "borrower"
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

// operationQueries は API と同じく、共通の照会から lending の Operation を読む。
func operationQueries(env *fixture) *processmanager.Queries {
	return processmanager.NewLegacyQueries(env.access, env.clock, env.service)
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

	bob := appactor.Principal{UserID: "bob", Role: "borrower"}
	env.access.Memberships["bob"] = []lendingtest.Membership{
		{OrganizationID: "lab", ValidUntil: env.clock.Time.Add(time.Hour)},
	}

	for _, test := range []struct {
		name   string
		caller appactor.Principal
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

			got, getErr := operationQueries(&env).Get(t.Context(), test.caller, test.id)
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
	env.access.Borrowers["alice"] = appactor.BorrowerReference{OrganizationID: "alice"}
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
	_, err = operationQueries(&env).Get(t.Context(), env.alice, operation.ID)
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

// 依頼キーの形式は、ほかの Operation の受付と同じく認可より先に確かめる。
func TestRequestStateChangeValidatesKeyBeforeAuthorization(t *testing.T) {
	t.Parallel()

	env := newFixture()
	view := create(t, &env)

	_, err := env.service.RequestStateChange(t.Context(), env.alice, view.ID, "1234567", app.Pause)
	assertCode(t, err, "request.invalid_idempotency_key")

	_, err = env.service.RequestStateChange(t.Context(), env.alice, view.ID, "12345678", app.Pause)
	assertCode(t, err, "auth.owner_required")
}
