package database_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"testing/fstest"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

func TestMigrateAllAcceptsWiredContextScopes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "management.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	identityMigrations := fstest.MapFS{
		"0001_init.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE identity_rows (id TEXT PRIMARY KEY);"),
		},
	}
	lendingMigrations := fstest.MapFS{
		"0001_init.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE lending_rows (id TEXT PRIMARY KEY);"),
		},
	}

	err = database.MigrateAll(ctx, db,
		database.Migration{Scope: "identity", Files: identityMigrations},
		database.Migration{Scope: "lending", Files: lendingMigrations},
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, testCase := range []struct {
		name  string
		table string
	}{
		{name: "identity migration", table: "identity_rows"},
		{name: "lending migration", table: "lending_rows"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var exists int

			queryErr := db.QueryRowContext(
				ctx,
				"SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)",
				testCase.table,
			).Scan(&exists)
			if queryErr != nil {
				t.Fatal(queryErr)
			}

			if exists != 1 {
				t.Errorf("migration table %q was not created", testCase.table)
			}
		})
	}
}

func TestMigrateBacksUpBeforeChangingExistingData(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "management.db")

	db, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	first := fstest.MapFS{
		"0001_init.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE entries (id INTEGER PRIMARY KEY, label TEXT NOT NULL);"),
		},
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: "test", Files: first})
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(
		ctx,
		"INSERT INTO entries (id, label) VALUES (1, 'before')",
	)
	if err != nil {
		t.Fatal(err)
	}

	second := fstest.MapFS{
		"0001_init.sql": first["0001_init.sql"],
		"0002_change.sql": &fstest.MapFile{
			Data: []byte("ALTER TABLE entries ADD COLUMN note TEXT;"),
		},
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: "test", Files: second})
	if err != nil {
		t.Fatal(err)
	}

	backups, err := filepath.Glob(path + ".before-test-0002_change.sql-*.db")
	if err != nil {
		t.Fatal(err)
	}

	if len(backups) != 1 {
		t.Fatalf("migration backups = %v, want one backup", backups)
	}

	backupPath := backups[0]

	backup, err := database.Open(ctx, backupPath)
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

	if label != "before" {
		t.Fatalf("backup label = %q", label)
	}

	var count int

	err = backup.QueryRowContext(ctx, "SELECT COUNT(*) FROM pragma_table_info('entries') WHERE name = 'note'").
		Scan(&count)
	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("pre-migration backup contains the new column")
	}

	before, err := os.ReadFile(filepath.Clean(backupPath))
	if err != nil {
		t.Fatal(err)
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: "test", Files: second})
	if err != nil {
		t.Fatal(err)
	}

	after, err := os.ReadFile(filepath.Clean(backupPath))
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Fatal("restart replaced the pre-migration backup")
	}
}

func TestOpenResolvesRelativePathAndEscapesURICharacters(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	// Windows does not allow "?" in file names; "#", "%" and the space still exercise the URI escaping there.
	fileName := "database ?#%.db"
	if runtime.GOOS == "windows" {
		fileName = "database #%.db"
	}

	databasePath := filepath.Join(t.TempDir(), fileName)

	relativePath, err := filepath.Rel(workingDirectory, databasePath)
	if err != nil {
		t.Fatal(err)
	}

	db, err := database.Open(ctx, relativePath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	var (
		sequence         int
		name, openedPath string
	)

	err = db.QueryRowContext(ctx, "PRAGMA database_list").Scan(&sequence, &name, &openedPath)
	if err != nil {
		t.Fatal(err)
	}

	expectedFile, err := os.Stat(databasePath)
	if err != nil {
		t.Fatal(err)
	}

	openedFile, err := os.Stat(openedPath)
	if err != nil {
		t.Fatal(err)
	}

	if name != "main" || !os.SameFile(expectedFile, openedFile) {
		t.Fatalf("main database = %q at %q, want %q", name, openedPath, databasePath)
	}
}

func TestOpenSupportsMemoryDatabase(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	db, err := database.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(ctx, "CREATE TABLE entries (id INTEGER PRIMARY KEY)")
	if err != nil {
		t.Fatal(err)
	}
}

func TestOpenCreatesPrivateDatabaseFile(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("Windows uses ACLs rather than Unix permission bits")
	}

	ctx := context.Background()
	directory := filepath.Join(t.TempDir(), "private-data")
	databasePath := filepath.Join(directory, "management.db")

	db, err := database.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	directoryInfo, err := os.Stat(directory)
	if err != nil {
		t.Fatal(err)
	}

	if mode := directoryInfo.Mode().Perm(); mode != 0o700 {
		t.Fatalf("database directory permissions = %04o, want 0700", mode)
	}

	fileInfo, err := os.Stat(databasePath)
	if err != nil {
		t.Fatal(err)
	}

	if mode := fileInfo.Mode().Perm(); mode != 0o600 {
		t.Fatalf("database file permissions = %04o, want 0600", mode)
	}
}

func TestMigrateRejectsUnknownAndFailedVersions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "management.db")

	db, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	first := fstest.MapFS{
		"0001_init.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE entries (id INTEGER PRIMARY KEY);"),
		},
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: "test", Files: first})
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(
		ctx,
		"INSERT INTO schema_migrations (scope, name) VALUES ('test', '0003_future.sql')",
	)
	if err != nil {
		t.Fatal(err)
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: "test", Files: first})
	if err == nil {
		t.Fatal("older binary accepted a newer database version")
	}

	_, err = db.ExecContext(
		ctx,
		"DELETE FROM schema_migrations WHERE name = '0003_future.sql'",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(
		ctx,
		"INSERT INTO schema_migrations (scope, name) VALUES ('future', '0001_init.sql')",
	)
	if err != nil {
		t.Fatal(err)
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: "test", Files: first})
	if err == nil {
		t.Fatal("older binary accepted an unknown migration scope")
	}

	_, err = db.ExecContext(
		ctx,
		"DELETE FROM schema_migrations WHERE scope = 'future'",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(
		ctx,
		"INSERT INTO schema_migration_failures (scope, name) VALUES ('future', '0001_init.sql')",
	)
	if err != nil {
		t.Fatal(err)
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: "test", Files: first})
	if err == nil {
		t.Fatal("older binary accepted an unknown failed migration scope")
	}

	_, err = db.ExecContext(
		ctx,
		"DELETE FROM schema_migration_failures WHERE scope = 'future'",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, `INSERT INTO schema_migration_attempts (scope, name, generation)
		VALUES ('future', '0001_init.sql', 'generation')`)
	if err != nil {
		t.Fatal(err)
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: "test", Files: first})
	if err == nil {
		t.Fatal("older binary accepted an unknown migration attempt scope")
	}

	_, err = db.ExecContext(
		ctx,
		"DELETE FROM schema_migration_attempts WHERE scope = 'future'",
	)
	if err != nil {
		t.Fatal(err)
	}

	broken := fstest.MapFS{
		"0001_init.sql":   first["0001_init.sql"],
		"0002_broken.sql": &fstest.MapFile{Data: []byte("THIS IS NOT SQL;")},
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: "test", Files: broken})
	if err == nil {
		t.Fatal("invalid migration succeeded")
	}

	err = database.MigrateAll(ctx, db, database.Migration{Scope: "test", Files: first})
	if err == nil {
		t.Fatal("restart ignored a failed migration marker")
	}
}
