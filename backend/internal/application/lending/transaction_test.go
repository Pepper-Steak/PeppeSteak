package lending_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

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

	operations := make(chan processmanager.OperationView, count)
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

	var first processmanager.OperationView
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
		appactor.Principal{UserID: "owner2"},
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
	_, err = env.service.GetForBorrower(t.Context(), appactor.Principal{}, "alice")
	assertCode(t, err, "auth.unauthenticated")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = env.service.Create(ctx, env.owner, env.command)
	if !errors.Is(err, context.Canceled) || len(env.store.Lendings) != 0 {
		t.Fatalf("canceled = %v", err)
	}
}
