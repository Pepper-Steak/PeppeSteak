package lending_test

import (
	"context"
	"errors"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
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
	owner   appactor.Principal
	alice   appactor.Principal
	command app.CreateCommand
}

type auditCollector []appaudit.Event

func (a *auditCollector) Record(_ context.Context, event *appaudit.Event) {
	*a = append(*a, *event)
}

func newFixture() fixture {
	store := lendingtest.NewStore()
	access := &lendingtest.Access{
		Profiles: map[string]identity.MeView{
			"owner": {ID: "owner", Role: "owner"}, "alice": {ID: "alice", Role: "borrower"},
			"bob": {ID: "bob", Role: "borrower"}, "owner2": {ID: "owner2", Role: "owner"},
		},
		Borrowers: map[string]appactor.BorrowerReference{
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
		owner: appactor.Principal{
			UserID: "owner",
			Role:   "owner",
		},
		alice: appactor.Principal{UserID: "alice", Role: "borrower"},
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
	return app.BorrowerData{Kind: appactor.BorrowerKindUser, ID: id}
}

func organization(id string) app.BorrowerData {
	return app.BorrowerData{Kind: appactor.BorrowerKindOrganization, ID: id}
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
			edit: func(f *fixture) { f.access.Borrowers["alice"] = appactor.BorrowerReference{} },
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

func newUpdateFixture(t *testing.T) (fixture, *auditCollector, app.View) {
	t.Helper()

	env := newFixture()
	events := &auditCollector{}
	env.service = app.NewService(env.store, env.access, env.clock, &lendingtest.IDs{}, events)

	view := create(t, &env)

	return env, events, view
}
