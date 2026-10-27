package database_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

func TestMigrateBacksUpBeforeChangingExistingData(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "management.db")
	db, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	first := fstest.MapFS{"0001_init.sql": &fstest.MapFile{Data: []byte("CREATE TABLE entries (id INTEGER PRIMARY KEY, label TEXT NOT NULL);")}}
	if err = database.Migrate(ctx, db, "test", first); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "INSERT INTO entries (id, label) VALUES (1, 'before')"); err != nil {
		t.Fatal(err)
	}

	second := fstest.MapFS{
		"0001_init.sql":   first["0001_init.sql"],
		"0002_change.sql": &fstest.MapFile{Data: []byte("ALTER TABLE entries ADD COLUMN note TEXT;")},
	}
	if err = database.Migrate(ctx, db, "test", second); err != nil {
		t.Fatal(err)
	}

	backupPath := path + ".before-test-0002_change.sql.db"
	backup, err := database.Open(ctx, backupPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = backup.Close() })
	var label string
	if err = backup.QueryRowContext(ctx, "SELECT label FROM entries WHERE id = 1").Scan(&label); err != nil {
		t.Fatal(err)
	}
	if label != "before" {
		t.Fatalf("backup label = %q", label)
	}
	var count int
	if err = backup.QueryRowContext(ctx, "SELECT COUNT(*) FROM pragma_table_info('entries') WHERE name = 'note'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("pre-migration backup contains the new column")
	}

	before, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatal(err)
	}
	if err = database.Migrate(ctx, db, "test", second); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("restart replaced the pre-migration backup")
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

	first := fstest.MapFS{"0001_init.sql": &fstest.MapFile{Data: []byte("CREATE TABLE entries (id INTEGER PRIMARY KEY);")}}
	if err = database.Migrate(ctx, db, "test", first); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "INSERT INTO schema_migrations (scope, name) VALUES ('test', '0003_future.sql')"); err != nil {
		t.Fatal(err)
	}
	if err = database.Migrate(ctx, db, "test", first); err == nil {
		t.Fatal("older binary accepted a newer database version")
	}
	if _, err = db.ExecContext(ctx, "DELETE FROM schema_migrations WHERE name = '0003_future.sql'"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "INSERT INTO schema_migrations (scope, name) VALUES ('future', '0001_init.sql')"); err != nil {
		t.Fatal(err)
	}
	if err = database.Migrate(ctx, db, "test", first); err == nil {
		t.Fatal("older binary accepted an unknown migration scope")
	}
	if _, err = db.ExecContext(ctx, "DELETE FROM schema_migrations WHERE scope = 'future'"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "INSERT INTO schema_migration_failures (scope, name) VALUES ('future', '0001_init.sql')"); err != nil {
		t.Fatal(err)
	}
	if err = database.Migrate(ctx, db, "test", first); err == nil {
		t.Fatal("older binary accepted an unknown failed migration scope")
	}
	if _, err = db.ExecContext(ctx, "DELETE FROM schema_migration_failures WHERE scope = 'future'"); err != nil {
		t.Fatal(err)
	}

	broken := fstest.MapFS{
		"0001_init.sql":   first["0001_init.sql"],
		"0002_broken.sql": &fstest.MapFile{Data: []byte("THIS IS NOT SQL;")},
	}
	if err = database.Migrate(ctx, db, "test", broken); err == nil {
		t.Fatal("invalid migration succeeded")
	}
	if err = database.Migrate(ctx, db, "test", first); err == nil {
		t.Fatal("restart ignored a failed migration marker")
	}
}
