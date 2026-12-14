package lending_test

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	infra "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/lending"
)

// 固定長の日時にそろえる前の migration だけを当てた DB に、time.RFC3339Nano で書いた行を入れる。
func openBeforeFixedTimestamps(t *testing.T) *sql.DB {
	t.Helper()

	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "lending.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	files, err := infra.Migrations()
	if err != nil {
		t.Fatal(err)
	}

	before := fstest.MapFS{}

	for _, name := range []string{"0001_init.sql", "0002_operation_receipt_request_identity.sql"} {
		data, readErr := fs.ReadFile(files, name)
		if readErr != nil {
			t.Fatal(readErr)
		}

		before[name] = &fstest.MapFile{Data: data}
	}

	err = database.MigrateAll(
		t.Context(),
		db,
		database.Migration{Scope: infra.MigrationScope, Files: before},
	)
	if err != nil {
		t.Fatal(err)
	}

	return db
}

func TestFixedTimestampMigrationKeepsExistingRows(t *testing.T) {
	t.Parallel()

	db := openBeforeFixedTimestamps(t)

	for _, statement := range []string{
		`INSERT INTO lending_lendings VALUES
			('lending-1', 'user', 'alice', '2030-01-02T03:04:05Z', 4, 8192, 100, 2, 1, 'active', 1),
			('lending-2', 'user', 'bob', '2030-01-02T03:04:05.0000006Z', 4, 8192, 100, 2, 1, 'active', 1)`,
		`INSERT INTO lending_operations VALUES
			('operation-1', 'owner', 'pause_lending', 'lending-1', 'pending', '2030-01-02T03:04:05.5Z')`,
		`INSERT INTO lending_operation_receipts VALUES
			('owner', 'key-1', 'operation-1', 'pause_lending', 'lending-1', 'pending',
			 '2030-01-02T03:04:05.5Z', '["lending","pause_lending","lending-1"]')`,
	} {
		_, err := db.ExecContext(t.Context(), statement)
		if err != nil {
			t.Fatal(err)
		}
	}

	migrate(t, db)

	for query, want := range map[string]string{
		`SELECT expires_at FROM lending_lendings WHERE id = 'lending-1'`: "2030-01-02T03:04:05.000000000Z",
		`SELECT expires_at FROM lending_lendings WHERE id = 'lending-2'`: "2030-01-02T03:04:05.000000600Z",
		`SELECT created_at FROM lending_operations`:                      "2030-01-02T03:04:05.500000000Z",
		`SELECT created_at FROM lending_operation_receipts`:              "2030-01-02T03:04:05.500000000Z",
	} {
		var got string

		err := db.QueryRowContext(t.Context(), query).Scan(&got)
		if err != nil || got != want {
			t.Errorf("%s = %q, %v, want %q", query, got, err, want)
		}
	}

	err := infra.NewStore(db).Transact(t.Context(), func(tx app.Transaction) error {
		lending, findErr := tx.Find(t.Context(), "lending-2")
		if findErr != nil {
			return findErr
		}

		want := time.Date(2030, 1, 2, 3, 4, 5, 600, time.UTC)
		if !lending.ExpiresAt().Equal(want) {
			t.Errorf("expiry = %s, want %s", lending.ExpiresAt(), want)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTimestampFormatIsEnforced(t *testing.T) {
	t.Parallel()

	db := openBeforeFixedTimestamps(t)
	migrate(t, db)

	for _, statement := range []string{
		`INSERT INTO lending_lendings VALUES
			('lending-1', 'user', 'alice', '2030-01-02T03:04:05Z', 4, 8192, 100, 2, 1, 'active', 1)`,
		`INSERT INTO lending_operations VALUES
			('operation-1', 'owner', 'pause_lending', 'lending-1', 'pending', '2030-01-02 03:04:05')`,
	} {
		_, err := db.ExecContext(t.Context(), statement)
		if err == nil {
			t.Errorf("accepted a variable-length timestamp: %s", statement)
		}
	}

	// 作り直した受付記録の表も、存在しない Operation を指せない。
	_, err := db.ExecContext(t.Context(), `INSERT INTO lending_operation_receipts VALUES
		('owner', 'key-1', 'missing', 'pause_lending', 'lending-1', 'pending',
		 '2030-01-02T03:04:05.000000000Z', '[]')`)
	if err == nil {
		t.Error("accepted a receipt for a missing operation")
	}

	// 受付記録の時刻の CHECK は、指す Operation がある行で確かめる。形だけが違う行は断り、正しい形なら入る。
	_, err = db.ExecContext(t.Context(), `INSERT INTO lending_operations VALUES
		('operation-1', 'owner', 'pause_lending', 'lending-1', 'pending', '2030-01-02T03:04:05.000000000Z')`)
	if err != nil {
		t.Fatal(err)
	}

	receipt := `INSERT INTO lending_operation_receipts VALUES
		('owner', 'key-2', 'operation-1', 'pause_lending', 'lending-1', 'pending', ?, '[]')`

	_, err = db.ExecContext(t.Context(), receipt, "2030-01-02T03:04:05Z")
	if err == nil {
		t.Error("accepted a receipt with a variable-length timestamp")
	}

	_, err = db.ExecContext(t.Context(), receipt, "2030-01-02T03:04:05.000000000Z")
	if err != nil {
		t.Fatalf("rejected a receipt with the enforced format: %v", err)
	}

	err = infra.NewStore(db).Transact(t.Context(), func(tx app.Transaction) error {
		borrower, borrowerErr := domain.NewBorrower("alice", "")
		if borrowerErr != nil {
			return borrowerErr
		}

		limits, limitsErr := domain.NewResources(4, 8192, 100, 2, 1)
		if limitsErr != nil {
			return limitsErr
		}

		lending, restoreErr := domain.Restore(
			"lending-1",
			borrower,
			time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC),
			limits,
			domain.Active,
			1,
		)
		if restoreErr != nil {
			return restoreErr
		}

		return tx.Add(t.Context(), lending)
	})
	if err != nil {
		t.Fatalf("the store must write the enforced format: %v", err)
	}
}

func migrate(t *testing.T, db *sql.DB) {
	t.Helper()

	files, err := infra.Migrations()
	if err != nil {
		t.Fatal(err)
	}

	err = database.MigrateAll(
		t.Context(),
		db,
		database.Migration{Scope: infra.MigrationScope, Files: files},
	)
	if err != nil {
		t.Fatal(err)
	}
}
