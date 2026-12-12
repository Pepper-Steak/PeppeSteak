package identity

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent"
)

func TestManagementRecords(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "identity.db"))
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

	user, err := domain.NewUser("alice", "Alice", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	err = NewRepository(client).Add(ctx, user)
	if err != nil {
		t.Fatal(err)
	}

	tx, err := client.Tx(ctx)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	invite, err := domain.NewInvitation("invite", "alice", "", "digest", now)
	if err != nil {
		t.Fatal(err)
	}

	err = insertInvitation(ctx, tx, invite)
	if err != nil {
		t.Fatal(err)
	}

	got, err := findInvitation(ctx, tx, "digest")
	if err != nil || got.ID() != invite.ID() || !got.ExpiresAt().Equal(invite.ExpiresAt()) {
		t.Fatalf("invitation = %v, %v", got, err)
	}

	_, err = findInvitation(ctx, tx, "missing")
	if !errors.Is(err, domain.ErrInvitationNotFound) {
		t.Fatalf("missing invitation: %v", err)
	}

	checkInvitationStates(ctx, t, tx, now)

	link, err := domain.NewExternalIdentity("link", "issuer", "subject", "Alice", now)
	if err != nil {
		t.Fatal(err)
	}

	err = insertExternalIdentity(ctx, tx, "alice", link)
	if err != nil {
		t.Fatal(err)
	}

	links, err := loadExternalIdentities(ctx, tx, "alice")
	if err != nil || len(links) != 1 || links[0].Subject() != "subject" {
		t.Fatalf("links = %v, %v", links, err)
	}

	duplicate, err := domain.NewExternalIdentity("another", "issuer", "subject", "Alice", now)
	if err != nil {
		t.Fatal(err)
	}

	err = insertExternalIdentity(
		ctx,
		tx,
		"alice",
		duplicate,
	)
	if !errors.Is(
		err,
		domain.ErrExternalIdentityConflict,
	) {
		t.Fatalf("duplicate: %v", err)
	}

	err = tx.Commit()
	if err != nil {
		t.Fatal(err)
	}
}

func checkInvitationStates(ctx context.Context, t *testing.T, tx *ent.Tx, now time.Time) {
	t.Helper()

	duplicate, err := domain.NewInvitation("invite-duplicate", "alice", "", "digest", now)
	if err != nil {
		t.Fatal(err)
	}

	err = insertInvitation(ctx, tx, duplicate)
	if !ent.IsConstraintError(err) {
		t.Fatalf("duplicate digest: %v", err)
	}

	expired, err := domain.RestoreInvitation(
		"old",
		"alice",
		"",
		"old-digest",
		now.Add(-time.Hour),
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = insertInvitation(ctx, tx, expired)
	if err != nil {
		t.Fatal(err)
	}

	got, err := findInvitation(ctx, tx, "old-digest")
	if err != nil || got.Consumed() || !got.ExpiresAt().Equal(expired.ExpiresAt()) {
		t.Fatalf("expired invitation = %v, %v", got, err)
	}

	_, err = got.Consume(now)
	if !errors.Is(err, domain.ErrInvitationGone) {
		t.Fatalf("consume expired invitation: %v", err)
	}

	used, err := domain.RestoreInvitation(
		"used",
		"alice",
		"",
		"used-digest",
		now.Add(time.Hour),
		true,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = insertInvitation(ctx, tx, used)
	if err != nil {
		t.Fatal(err)
	}

	got, err = findInvitation(ctx, tx, "used-digest")
	if err != nil || !got.Consumed() || !got.ExpiresAt().Equal(used.ExpiresAt()) {
		t.Fatalf("consumed invitation = %v, %v", got, err)
	}
}
