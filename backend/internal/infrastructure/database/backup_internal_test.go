package database

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateMigrationBackupPublishesOnlyAfterVacuumSucceeds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	databasePath := filepath.Join(t.TempDir(), "management.db")
	db, err := Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err = db.ExecContext(ctx, "CREATE TABLE entries (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}

	backupPath := databasePath + ".before-test.db"
	canceledContext, cancel := context.WithCancel(ctx)
	cancel()
	if err = createMigrationBackup(canceledContext, db, backupPath); err == nil {
		t.Fatal("backup succeeded with a canceled context")
	}
	if _, err = os.Stat(backupPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("backup path stat error = %v, want os.ErrNotExist", err)
	}
	temporaryBackups, err := filepath.Glob(filepath.Join(
		filepath.Dir(backupPath),
		"."+filepath.Base(backupPath)+".tmp-*",
	))
	if err != nil {
		t.Fatal(err)
	}
	if len(temporaryBackups) != 0 {
		t.Fatalf("temporary backups remain after failure: %v", temporaryBackups)
	}

	if err = createMigrationBackup(ctx, db, backupPath); err != nil {
		t.Fatal(err)
	}
	backup, err := Open(ctx, backupPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = backup.Close() })
	var count int
	if err = backup.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'entries'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("published backup does not contain the source database schema")
	}
}

func TestBackupBeforeMigrationRefreshesExistingBackup(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	databasePath := filepath.Join(t.TempDir(), "management.db")
	db, err := Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err = db.ExecContext(ctx, "CREATE TABLE entries (label TEXT NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "INSERT INTO entries (label) VALUES ('original')"); err != nil {
		t.Fatal(err)
	}

	err = backupBeforeMigration(ctx, db, "test", "0002_change.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE entries SET label = 'restored'"); err != nil {
		t.Fatal(err)
	}

	err = backupBeforeMigration(ctx, db, "test", "0002_change.sql")
	if err != nil {
		t.Fatal(err)
	}

	backupPath := databasePath + ".before-test-0002_change.sql.db"
	backup, err := Open(ctx, backupPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = backup.Close() })
	var label string
	err = backup.QueryRowContext(ctx, "SELECT label FROM entries").Scan(&label)
	if err != nil {
		t.Fatal(err)
	}
	if label != "restored" {
		t.Fatalf("backup label = %q, want current pre-migration value %q", label, "restored")
	}
}
