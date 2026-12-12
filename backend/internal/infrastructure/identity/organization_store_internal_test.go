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

func organizationStore(t *testing.T) (*ManagementStore, *Repository) {
	t.Helper()

	ctx := context.Background()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "organizations.db"))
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

	client := NewClient(db)

	return NewManagementStore(client), NewRepository(client)
}

func TestOrganizationRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store, repository := organizationStore(t)
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	google, err := domain.NewGoogleAccounts(domain.GoogleAccountsWorkspace, "example.ac.jp")
	if err != nil {
		t.Fatal(err)
	}

	organization, err := domain.ApplyOrganization(
		"org_lab",
		"Lab",
		"research",
		google,
		"alice",
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		return tx.AddOrganization(ctx, &organization)
	})
	if err != nil {
		t.Fatal(err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		stored, findErr := tx.FindOrganization(ctx, "org_lab")
		if findErr != nil {
			return findErr
		}

		findErr = stored.Approve(google, true)
		if findErr != nil {
			return findErr
		}

		findErr = stored.AdmitInvitedMember(
			"bob",
			time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
		)
		if findErr != nil {
			return findErr
		}

		return tx.SaveOrganization(ctx, &stored)
	})
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := repository.FindOrganization(ctx, "org_lab")
	if err != nil {
		t.Fatal(err)
	}

	if !loaded.Approved() || loaded.Version() != 2 || loaded.ActiveMemberCount(now) != 2 ||
		!loaded.HasActiveAdminRole("alice", now) || loaded.HasActiveAdminRole("bob", now) ||
		loaded.GoogleAccounts().WorkspaceDomain() != "example.ac.jp" ||
		!loaded.WorkspaceMembersCanCreate() || !loaded.CreatedAt().Equal(now) {
		t.Fatalf("loaded = %+v", loaded)
	}

	// 古い版での保存は競合にする。
	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		return tx.SaveOrganization(ctx, &organization)
	})
	if !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("stale save: %v", err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		return tx.DeleteOrganization(ctx, "org_lab")
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = repository.FindOrganization(ctx, "org_lab")
	if !errors.Is(err, domain.ErrOrganizationNotFound) {
		t.Fatalf("deleted: %v", err)
	}
}

func TestOrganizationInvitationCleanup(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store, _ := organizationStore(t)
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	open, err := domain.NewInvitation("open", "carol", "org_lab", "digest-open", now)
	if err != nil {
		t.Fatal(err)
	}

	personal, err := domain.NewInvitation("personal", "dave", "", "digest-personal", now)
	if err != nil {
		t.Fatal(err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		saveErr := tx.SaveInvitation(ctx, open)
		if saveErr != nil {
			return saveErr
		}

		return tx.SaveInvitation(ctx, personal)
	})
	if err != nil {
		t.Fatal(err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		count, countErr := tx.UnusedInvitationIDs(ctx, "org_lab", now)
		if countErr != nil || len(count) != 1 {
			t.Errorf("count = %v %v", count, countErr)
		}

		expired, countErr := tx.UnusedInvitationIDs(ctx, "org_lab", now.Add(73*time.Hour))
		if countErr != nil || len(expired) != 0 {
			t.Errorf("expired count = %v %v", expired, countErr)
		}

		return tx.DeleteUnusedInvitations(ctx, "org_lab")
	})
	if err != nil {
		t.Fatal(err)
	}

	err = store.Transact(ctx, func(tx app.ManagementTransaction) error {
		_, findErr := tx.FindInvitation(ctx, "digest-open")
		if !errors.Is(findErr, domain.ErrInvitationNotFound) {
			t.Errorf("organization invitation remains: %v", findErr)
		}

		_, findErr = tx.FindInvitation(ctx, "digest-personal")

		return findErr
	})
	if err != nil {
		t.Fatalf("personal invitation must remain: %v", err)
	}
}
