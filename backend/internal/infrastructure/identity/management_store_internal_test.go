package identity

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

var errTestRollback = errors.New("abort")

func TestManagementTransactionRollbackAndConcurrentConsumption(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "management.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	migrations, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: MigrationScope, Files: migrations})
	if err != nil {
		t.Fatal(err)
	}

	store := NewManagementStore(NewClient(db))

	account, err := domain.NewUser("alice", "Alice", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	invite, err := domain.NewInvitation("invite", account.ID(), "", "digest", now)
	if err != nil {
		t.Fatal(err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		addErr := tx.AddUser(ctx, account)
		if addErr != nil {
			return addErr
		}

		return tx.SaveInvitation(ctx, invite)
	})
	if err != nil {
		t.Fatal(err)
	}

	verifyManagementRollback(ctx, t, store, account, now)

	const attempts = 8

	results := make(chan error, attempts)

	var workers sync.WaitGroup
	for range attempts {
		workers.Go(func() {
			results <- store.Transact(ctx, func(tx app.ManagementTransaction) error {
				return acceptTestInvitation(ctx, tx, now)
			})
		})
	}

	workers.Wait()
	close(results)

	successes := 0

	for result := range results {
		if result == nil {
			successes++

			continue
		}

		if !errors.Is(result, domain.ErrInvitationGone) {
			t.Fatalf("unexpected result: %v", result)
		}
	}

	if successes != 1 {
		t.Fatalf("successes = %d", successes)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		account, findErr := tx.FindUser(ctx, "alice")
		if findErr != nil {
			return findErr
		}

		if len(account.ExternalIdentities()) != 1 {
			t.Fatal("accepted identity was not saved")
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func verifyManagementRollback(
	ctx context.Context,
	t *testing.T,
	store *ManagementStore,
	account domain.User,
	now time.Time,
) {
	t.Helper()

	fail := errTestRollback

	err := store.Transact(ctx, func(tx app.ManagementTransaction) error {
		user, findErr := tx.FindUser(ctx, account.ID())
		if findErr != nil {
			return findErr
		}

		link, linkErr := domain.NewExternalIdentity("link", "issuer", "subject", "Alice", now)
		if linkErr != nil {
			return linkErr
		}

		linkErr = user.LinkExternalIdentity(link)
		if linkErr != nil {
			return linkErr
		}

		linkErr = tx.SaveUser(ctx, user)
		if linkErr != nil {
			return linkErr
		}

		current, findErr := tx.FindInvitation(ctx, "digest")
		if findErr != nil {
			return findErr
		}

		current, findErr = current.Consume(now)
		if findErr != nil {
			return findErr
		}

		saveErr := tx.SaveInvitation(ctx, current)
		if saveErr != nil {
			return saveErr
		}

		return fail
	})
	if !errors.Is(err, fail) {
		t.Fatalf("rollback: %v", err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		user, findErr := tx.FindUser(ctx, account.ID())
		if findErr != nil {
			return findErr
		}

		if len(user.ExternalIdentities()) != 0 {
			t.Fatal("rolled back external identity remains")
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func acceptTestInvitation(ctx context.Context, tx app.ManagementTransaction, now time.Time) error {
	current, err := tx.FindInvitation(ctx, "digest")
	if err != nil {
		return err
	}

	current, err = current.Consume(now)
	if err != nil {
		return err
	}

	account, err := tx.FindUser(ctx, "alice")
	if err != nil {
		return err
	}

	link, err := domain.NewExternalIdentity("link", "issuer", "subject", "Alice", now)
	if err != nil {
		return err
	}

	err = account.LinkExternalIdentity(link)
	if err != nil {
		return err
	}

	err = tx.SaveUser(ctx, account)
	if err != nil {
		return err
	}

	return tx.SaveInvitation(ctx, current)
}
