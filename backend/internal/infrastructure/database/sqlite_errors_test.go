package database_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

var errCallback = errors.New("callback failed")

func TestIsBusyDetectsConcurrentWriter(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "busy.db")
	holder := openWithoutBusyTimeout(t, path)
	waiter := openWithoutBusyTimeout(t, path)

	lock, err := holder.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = lock.Close() })

	_, err = lock.ExecContext(ctx, "BEGIN IMMEDIATE")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _, _ = lock.ExecContext(ctx, "ROLLBACK") })

	_, err = waiter.ExecContext(ctx, "CREATE TABLE rows (id TEXT)")
	if !database.IsBusy(fmt.Errorf("wrapped: %w", err)) {
		t.Fatalf("expected busy, got %v", err)
	}

	if database.IsBusy(errCallback) || database.IsBusy(nil) {
		t.Fatal("non-SQLite errors must not be busy")
	}
}

func TestTransactCommitsOnlyOnSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "tx.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(ctx, "CREATE TABLE rows (id TEXT)")
	if err != nil {
		t.Fatal(err)
	}

	insert := func(id string, result error) error {
		return database.Transact(ctx, db, func(tx *sql.Tx) error {
			_, execErr := tx.ExecContext(ctx, "INSERT INTO rows (id) VALUES (?)", id)
			if execErr != nil {
				return fmt.Errorf("insert row: %w", execErr)
			}

			return result
		})
	}

	err = insert("kept", nil)
	if err != nil {
		t.Fatal(err)
	}

	err = insert("dropped", errCallback)
	if !errors.Is(err, errCallback) {
		t.Fatalf("expected callback error, got %v", err)
	}

	var count int

	err = db.QueryRowContext(ctx, "SELECT count(*) FROM rows WHERE id = 'kept'").Scan(&count)
	if err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}

	err = db.QueryRowContext(ctx, "SELECT count(*) FROM rows WHERE id = 'dropped'").Scan(&count)
	if err != nil || count != 0 {
		t.Fatalf("rolled back row remains: count=%d err=%v", count, err)
	}
}

func openWithoutBusyTimeout(t *testing.T, path string) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	return db
}
