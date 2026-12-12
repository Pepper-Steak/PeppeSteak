package database

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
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

	_, err = db.ExecContext(ctx, "CREATE TABLE entries (id INTEGER PRIMARY KEY)")
	if err != nil {
		t.Fatal(err)
	}

	backupPath := databasePath + ".before-test.db"
	canceledContext, cancel := context.WithCancel(ctx)
	cancel()

	err = createMigrationBackup(canceledContext, db, backupPath)
	if err == nil {
		t.Fatal("backup succeeded with a canceled context")
	}

	_, err = os.Stat(backupPath)
	if !errors.Is(err, os.ErrNotExist) {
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

	err = createMigrationBackup(ctx, db, backupPath)
	if err != nil {
		t.Fatal(err)
	}

	backup, err := Open(ctx, backupPath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = backup.Close() })

	var count int

	err = backup.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'entries'").
		Scan(&count)
	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatal("published backup does not contain the source database schema")
	}
}

func TestBeginMigrationAttemptCreatesFreshBackupAfterCompletion(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	databasePath := filepath.Join(t.TempDir(), "management.db")

	db, err := Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(ctx, "CREATE TABLE entries (label TEXT NOT NULL)")
	if err != nil {
		t.Fatal(err)
	}

	err = ensureMigrationTables(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, "INSERT INTO entries (label) VALUES ('original')")
	if err != nil {
		t.Fatal(err)
	}

	firstBackupPath, err := beginMigrationAttempt(ctx, db, "test", "0002_change.sql")
	if err != nil {
		t.Fatal(err)
	}

	err = finishMigrationAttempt(ctx, db, "test")
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, "UPDATE entries SET label = 'restored'")
	if err != nil {
		t.Fatal(err)
	}

	backupPath, err := beginMigrationAttempt(ctx, db, "test", "0002_change.sql")
	if err != nil {
		t.Fatal(err)
	}

	if backupPath == firstBackupPath {
		t.Fatal("new migration attempt reused the previous generation's backup")
	}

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

func TestMigrateResumeKeepsOriginalBackupAcrossMigrations(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	databasePath := filepath.Join(t.TempDir(), "management.db")

	db, err := Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	err = ensureMigrationTables(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	first := fstest.MapFS{
		"0001_init.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE entries (id INTEGER PRIMARY KEY, label TEXT NOT NULL);"),
		},
	}

	err = MigrateAll(ctx, db, Migration{Scope: "test", Files: first})
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(
		ctx,
		"INSERT INTO entries (id, label) VALUES (1, 'original')",
	)
	if err != nil {
		t.Fatal(err)
	}

	migrations := fstest.MapFS{
		"0001_init.sql": first["0001_init.sql"],
		"0002_change.sql": &fstest.MapFile{
			Data: []byte("ALTER TABLE entries ADD COLUMN note TEXT;"),
		},
		"0003_broken.sql": &fstest.MapFile{Data: []byte("THIS IS NOT SQL;")},
	}

	pending, err := pendingMigrations(ctx, db, "test", migrations)
	if err != nil {
		t.Fatal(err)
	}

	if len(pending) != 2 || pending[0] != "0002_change.sql" {
		t.Fatalf("pending migrations = %v, want 0002 and 0003", pending)
	}

	backupPath, err := beginMigrationAttempt(ctx, db, "test", pending[0])
	if err != nil {
		t.Fatal(err)
	}

	if backupPath == "" {
		t.Fatal("migration attempt has no backup path")
	}

	err = applyMarkedMigration(ctx, db, "test", migrations, pending[0])
	if err != nil {
		t.Fatal(err)
	}

	backupsBeforeRestart, err := filepath.Glob(databasePath + ".before-test-*.db")
	if err != nil {
		t.Fatal(err)
	}

	// Close and reopen after the first migration's success marker was cleared, as if the process
	// stopped before starting the next migration.
	err = db.Close()
	if err != nil {
		t.Fatal(err)
	}

	db, err = Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}

	err = MigrateAll(ctx, db, Migration{Scope: "test", Files: migrations})
	if err == nil {
		t.Fatal("invalid second migration succeeded")
	}

	backups, err := filepath.Glob(databasePath + ".before-test-*.db")
	if err != nil {
		t.Fatal(err)
	}

	if len(backups) != len(backupsBeforeRestart) {
		t.Fatalf(
			"migration backups after restart = %v, want unchanged list %v",
			backups,
			backupsBeforeRestart,
		)
	}

	for i := range backups {
		if filepath.Base(backups[i]) != filepath.Base(backupsBeforeRestart[i]) {
			t.Fatalf(
				"migration backups after restart = %v, want unchanged list %v",
				backups,
				backupsBeforeRestart,
			)
		}
	}

	if !slices.ContainsFunc(backups, func(candidate string) bool {
		return filepath.Base(candidate) == filepath.Base(backupPath)
	}) {
		t.Fatalf("original migration backup %q is missing from %v", backupPath, backups)
	}

	backup, err := Open(ctx, backupPath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = backup.Close() })

	var label string

	err = backup.QueryRowContext(ctx, "SELECT label FROM entries WHERE id = 1").
		Scan(&label)
	if err != nil {
		t.Fatal(err)
	}

	if label != "original" {
		t.Fatalf("backup label = %q, want original pre-migration value", label)
	}

	var noteColumns int

	err = backup.QueryRowContext(ctx, "SELECT COUNT(*) FROM pragma_table_info('entries') WHERE name = 'note'").
		Scan(&noteColumns)
	if err != nil {
		t.Fatal(err)
	}

	if noteColumns != 0 {
		t.Fatal("backup contains the first migration applied before restart")
	}
}
