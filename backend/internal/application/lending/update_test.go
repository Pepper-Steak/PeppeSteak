package lending_test

import (
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

func TestUpdateRejections(t *testing.T) {
	t.Parallel()

	future := func(env *fixture) *time.Time {
		expiry := env.clock.Time.Add(48 * time.Hour)

		return &expiry
	}
	past := func(env *fixture) *time.Time {
		expiry := env.clock.Time.Add(-time.Hour)

		return &expiry
	}

	for _, test := range []struct {
		name    string
		caller  func(*fixture) appactor.Principal
		id      func(app.View) string
		prepare func(*testing.T, *fixture, app.View)
		command func(*fixture) app.UpdateCommand
		code    string
	}{
		{
			name:    "unauthenticated",
			caller:  func(*fixture) appactor.Principal { return appactor.Principal{} },
			command: func(env *fixture) app.UpdateCommand { return app.UpdateCommand{ExpiresAt: future(env)} },
			code:    "auth.unauthenticated",
		},
		{
			name:    "borrower",
			caller:  func(env *fixture) appactor.Principal { return env.alice },
			command: func(env *fixture) app.UpdateCommand { return app.UpdateCommand{ExpiresAt: future(env)} },
			code:    "auth.owner_required",
		},
		{
			name:    "unknown id",
			id:      func(app.View) string { return "missing" },
			command: func(env *fixture) app.UpdateCommand { return app.UpdateCommand{ExpiresAt: future(env)} },
			code:    "lending.not_found",
		},
		{
			name: "terminating",
			prepare: func(t *testing.T, env *fixture, view app.View) {
				t.Helper()
				setStatus(t, env, view.ID, domain.Terminating)
			},
			command: func(env *fixture) app.UpdateCommand { return app.UpdateCommand{ExpiresAt: future(env)} },
			code:    "lending.not_modifiable",
		},
		{
			name: "terminated",
			prepare: func(t *testing.T, env *fixture, view app.View) {
				t.Helper()
				setStatus(t, env, view.ID, domain.Terminated)
			},
			command: func(env *fixture) app.UpdateCommand {
				return app.UpdateCommand{Limits: &env.command.Limits}
			},
			code: "lending.not_modifiable",
		},
		{
			name:    "past expiry",
			command: func(env *fixture) app.UpdateCommand { return app.UpdateCommand{ExpiresAt: past(env)} },
			code:    "lending.expires_at_not_future",
		},
		{
			name:    "now expiry",
			command: func(env *fixture) app.UpdateCommand { return app.UpdateCommand{ExpiresAt: &env.clock.Time} },
			code:    "lending.expires_at_not_future",
		},
		{
			name: "limits below usage",
			prepare: func(t *testing.T, env *fixture, view app.View) {
				t.Helper()

				usage, err := domain.NewResources(2, 2048, 20, 2, 1)
				if err != nil {
					t.Fatal(err)
				}

				env.store.Usages[domain.ID(view.ID)] = usage
			},
			command: func(*fixture) app.UpdateCommand {
				return app.UpdateCommand{Limits: &app.ResourcesData{
					CPUCores: 2, MemoryMiB: 2048, StorageGiB: 20, InstanceCount: 1, PublicNameCount: 1,
				}}
			},
			code: "lending.limits_below_usage",
		},
		{
			name: "invalid limits",
			command: func(*fixture) app.UpdateCommand {
				return app.UpdateCommand{Limits: &app.ResourcesData{}}
			},
			code: "lending.invalid_limits",
		},
		{
			name:    "no changes",
			command: func(*fixture) app.UpdateCommand { return app.UpdateCommand{} },
			code:    "lending.no_changes",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env, events, view := newUpdateFixture(t)
			*events = nil

			if test.prepare != nil {
				test.prepare(t, &env, view)
			}

			caller := env.owner
			if test.caller != nil {
				caller = test.caller(&env)
			}

			id := view.ID
			if test.id != nil {
				id = test.id(view)
			}

			before := env.store.Lendings[domain.ID(view.ID)]

			_, err := env.service.Update(t.Context(), caller, id, test.command(&env))
			assertCode(t, err, test.code)

			if env.store.Lendings[domain.ID(view.ID)] != before {
				t.Fatal("rejected update changed the lending")
			}

			for _, event := range *events {
				if event.Action == "lending.update" {
					t.Fatalf("success audit recorded: %+v", event)
				}
			}

			if test.code == "auth.owner_required" &&
				(len(*events) != 1 || (*events)[0].Result != outcome.Denied()) {
				t.Fatalf("audit events = %+v", *events)
			}
		})
	}
}

func TestUpdateSuccess(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		status  domain.Status
		command func(*fixture) app.UpdateCommand
	}{
		{
			name:   "expiry only",
			status: domain.Active,
			command: func(env *fixture) app.UpdateCommand {
				expiry := env.clock.Time.Add(72 * time.Hour)

				return app.UpdateCommand{ExpiresAt: &expiry}
			},
		},
		{
			name:   "limits only on paused",
			status: domain.Paused,
			command: func(*fixture) app.UpdateCommand {
				return app.UpdateCommand{Limits: &app.ResourcesData{
					CPUCores: 4, MemoryMiB: 4096, StorageGiB: 40, InstanceCount: 3, PublicNameCount: 2,
				}}
			},
		},
		{
			name:   "both",
			status: domain.Active,
			command: func(env *fixture) app.UpdateCommand {
				expiry := env.clock.Time.Add(24 * time.Hour)

				return app.UpdateCommand{
					ExpiresAt: &expiry,
					Limits: &app.ResourcesData{
						CPUCores: 1, MemoryMiB: 1024, StorageGiB: 10, InstanceCount: 1, PublicNameCount: 1,
					},
				}
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env, events, view := newUpdateFixture(t)
			*events = nil

			usage, err := domain.NewResources(1, 1024, 10, 1, 1)
			if err != nil {
				t.Fatal(err)
			}

			env.store.Usages[domain.ID(view.ID)] = usage
			setStatus(t, &env, view.ID, test.status)

			before := env.store.Lendings[domain.ID(view.ID)]
			command := test.command(&env)

			got, err := env.service.Update(t.Context(), env.owner, view.ID, command)
			if err != nil {
				t.Fatal(err)
			}

			wantExpiry, wantLimits := view.ExpiresAt, view.Limits
			if command.ExpiresAt != nil {
				wantExpiry = *command.ExpiresAt
			}

			if command.Limits != nil {
				wantLimits = *command.Limits
			}

			if got.ID != view.ID || got.Status != test.status.String() ||
				!got.ExpiresAt.Equal(wantExpiry) || got.Limits != wantLimits ||
				got.Usage != (app.ResourcesData{
					CPUCores: 1, MemoryMiB: 1024, StorageGiB: 10, InstanceCount: 1, PublicNameCount: 1,
				}) {
				t.Fatalf("view = %+v", got)
			}

			stored := env.store.Lendings[domain.ID(view.ID)]
			if !stored.ExpiresAt().Equal(wantExpiry) || stored.Status() != test.status ||
				stored.Version() != before.Version()+1 ||
				stored.Limits().CPUCores() != wantLimits.CPUCores ||
				stored.Limits().PublicNameCount() != wantLimits.PublicNameCount {
				t.Fatalf("stored = %+v", stored)
			}

			if len(*events) != 1 || (*events)[0].Action != "lending.update" ||
				(*events)[0].Target != view.ID || (*events)[0].Result != outcome.Success() ||
				(*events)[0].Reason != "normal" {
				t.Fatalf("audit events = %+v", *events)
			}
		})
	}
}

func TestUpdateExtendsExpiredActiveLending(t *testing.T) {
	t.Parallel()

	env, _, view := newUpdateFixture(t)
	env.clock.Time = view.ExpiresAt.Add(time.Hour)

	expiry := env.clock.Time.Add(time.Hour)

	got, err := env.service.Update(
		t.Context(),
		env.owner,
		view.ID,
		app.UpdateCommand{ExpiresAt: &expiry},
	)
	if err != nil || !got.ExpiresAt.Equal(expiry) {
		t.Fatalf("view = %+v, err = %v", got, err)
	}
}

func TestUpdateVersionConflict(t *testing.T) {
	t.Parallel()

	env, events, view := newUpdateFixture(t)
	*events = nil

	env.store.FailAt, env.store.Failure, env.store.FailuresLeft = "save", domain.ErrVersionConflict, 10
	expiry := env.clock.Time.Add(24 * time.Hour)

	_, err := env.service.Update(
		t.Context(),
		env.owner,
		view.ID,
		app.UpdateCommand{ExpiresAt: &expiry},
	)
	assertCode(t, err, "request.concurrent_update")

	if env.store.FailuresLeft != 7 {
		t.Fatalf("attempts = %d, want 3", 10-env.store.FailuresLeft)
	}

	if len(*events) != 0 {
		t.Fatalf("audit events = %+v", *events)
	}

	if !env.store.Lendings[domain.ID(view.ID)].ExpiresAt().Equal(view.ExpiresAt) {
		t.Fatal("conflicting update was saved")
	}
}

func TestUpdateRetriesAfterVersionConflict(t *testing.T) {
	t.Parallel()

	env, events, view := newUpdateFixture(t)
	*events = nil

	env.store.FailAt, env.store.Failure, env.store.FailuresLeft = "save", domain.ErrVersionConflict, 1
	expiry := env.clock.Time.Add(24 * time.Hour)

	got, err := env.service.Update(
		t.Context(),
		env.owner,
		view.ID,
		app.UpdateCommand{ExpiresAt: &expiry},
	)
	if err != nil || !got.ExpiresAt.Equal(expiry) || len(*events) != 1 {
		t.Fatalf("view = %+v, err = %v, audit = %+v", got, err, *events)
	}
}
