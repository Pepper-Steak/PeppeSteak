package identity

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

func TestStaleInvitationConsumptionRollsBackIdentity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "stale.db"))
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
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	user, err := domain.NewUser("alice", "Alice", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	invite, err := domain.NewInvitation("invite", user.ID(), "", "digest", now)
	if err != nil {
		t.Fatal(err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		addErr := tx.AddUser(ctx, user)
		if addErr != nil {
			return addErr
		}

		return tx.SaveInvitation(ctx, invite)
	})
	if err != nil {
		t.Fatal(err)
	}

	stale, err := invite.Consume(now)
	if err != nil {
		t.Fatal(err)
	}

	err = store.Transact(
		ctx,
		func(tx app.ManagementTransaction) error { return tx.SaveInvitation(ctx, stale) },
	)
	if err != nil {
		t.Fatal(err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		account, findErr := tx.FindUser(ctx, user.ID())
		if findErr != nil {
			return findErr
		}

		link, linkErr := domain.NewExternalIdentity("link", "issuer", "subject", "Alice", now)
		if linkErr != nil {
			return linkErr
		}

		linkErr = account.LinkExternalIdentity(link)
		if linkErr != nil {
			return linkErr
		}

		linkErr = tx.SaveUser(ctx, account)
		if linkErr != nil {
			return linkErr
		}

		return tx.SaveInvitation(ctx, stale)
	})
	if !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("stale save = %v", err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		account, findErr := tx.FindUser(ctx, user.ID())
		if findErr != nil {
			return findErr
		}

		if len(account.ExternalIdentities()) != 0 {
			t.Error("external identity was not rolled back")
		}

		saved, findErr := tx.FindInvitation(ctx, "digest")
		if findErr != nil {
			return findErr
		}

		if !saved.Consumed() {
			t.Error("invitation became unconsumed")
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
