package identity

import (
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

func TestPersonalInvitationMigrationUsesOnlyPreOrganizationInvitations(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(ctx, `
		CREATE TABLE identity_users (id TEXT PRIMARY KEY, role TEXT NOT NULL);
		CREATE TABLE identity_invitations (user_id TEXT, organization_id TEXT, expires_at TEXT);
		CREATE TABLE schema_migrations (scope TEXT, name TEXT, applied_at TEXT);
		INSERT INTO schema_migrations VALUES ('identity', '0008_organizations.sql', '2026-12-10 10:00:00');
		INSERT INTO identity_users VALUES ('legacy', 'borrower'), ('later', 'borrower'), ('dev-alice', 'borrower');
		INSERT INTO identity_invitations VALUES
			('legacy', '', '2026-12-13T09:59:59Z'),
			('later', '', '2026-12-13T10:00:01Z');
	`)
	if err != nil {
		t.Fatal(err)
	}

	migrations, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}

	sql, err := fs.ReadFile(migrations, "0009_personal_invitation.sql")
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, string(sql))
	if err != nil {
		t.Fatal(err)
	}

	for id, want := range map[string]bool{"legacy": true, "later": false, "dev-alice": true} {
		var personal bool

		err = db.QueryRowContext(ctx, "SELECT personal_invite FROM identity_users WHERE id = ?", id).
			Scan(&personal)
		if err != nil || personal != want {
			t.Fatalf("personal_invite for %s = %v, want %v: %v", id, personal, want, err)
		}
	}
}
