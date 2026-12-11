package lending

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const lendingColumns = `id, borrower_kind, borrower_id, expires_at, cpu_cores,
	memory_mib, storage_gib, instance_count, public_name_count, status, version`

// Store implements lending persistence with short SQLite transactions.
type Store struct {
	db *sql.DB
}

// NewStore creates a lending store over the shared management database.
func NewStore(db *sql.DB) *Store { return &Store{db: db} }

// Transact runs a callback in one SQLite transaction and rolls it back on failure.
func (s *Store) Transact(ctx context.Context, fn func(app.Transaction) error) error {
	err := database.Transact(ctx, s.db, func(tx *sql.Tx) error {
		return fn(&transaction{tx: tx})
	})
	if err != nil {
		return mapBusyError(fmt.Errorf("lending transaction: %w", err))
	}

	return nil
}

type transaction struct {
	tx *sql.Tx
}

func (t *transaction) List(ctx context.Context) ([]domain.Lending, error) {
	query := "SELECT " + lendingColumns + " FROM lending_lendings ORDER BY id"

	rows, err := t.tx.QueryContext(ctx, query)
	if err != nil {
		return nil, mapBusyError(fmt.Errorf("list lendings: %w", err))
	}
	defer rows.Close() //nolint:errcheck // rows.Err reports iteration failures below

	lendings := make([]domain.Lending, 0)

	for rows.Next() {
		lending, scanErr := scanLending(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan lending: %w", scanErr)
		}

		lendings = append(lendings, lending)
	}

	err = rows.Err()
	if err != nil {
		return nil, mapBusyError(fmt.Errorf("iterate lendings: %w", err))
	}

	return lendings, nil
}

func (t *transaction) Find(ctx context.Context, id domain.ID) (domain.Lending, error) {
	query := "SELECT " + lendingColumns + " FROM lending_lendings WHERE id = ?"

	lending, err := scanLending(t.tx.QueryRowContext(ctx, query, string(id)))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Lending{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Lending{}, mapBusyError(fmt.Errorf("find lending: %w", err))
	}

	return lending, nil
}

func (t *transaction) Add(ctx context.Context, lending domain.Lending) error {
	borrower := borrowerColumns(lending.Borrower())

	exists, err := t.borrowerHasOpenLending(ctx, borrower.kind, borrower.id)
	if err != nil {
		return err
	}

	if exists {
		return domain.ErrDuplicate
	}

	_, err = t.tx.ExecContext(ctx, `INSERT INTO lending_lendings (
		id, borrower_kind, borrower_id, expires_at, cpu_cores, memory_mib, storage_gib,
		instance_count, public_name_count, status, version
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		string(lending.ID()), borrower.kind, borrower.id, formatTime(lending.ExpiresAt()),
		lending.Limits().CPUCores(), lending.Limits().MemoryMiB(), lending.Limits().StorageGiB(),
		lending.Limits().InstanceCount(), lending.Limits().PublicNameCount(),
		lending.Status().String(), lending.Version(),
	)
	if err != nil {
		if isConstraintError(err) {
			return t.mapAddConstraintError(ctx, borrower.kind, borrower.id)
		}

		return mapBusyError(fmt.Errorf("insert lending: %w", err))
	}

	return nil
}

func (t *transaction) Save(ctx context.Context, lending domain.Lending) error {
	borrower := borrowerColumns(lending.Borrower())

	result, err := t.tx.ExecContext(ctx, `UPDATE lending_lendings SET
		borrower_kind = ?, borrower_id = ?, expires_at = ?, cpu_cores = ?, memory_mib = ?,
		storage_gib = ?, instance_count = ?, public_name_count = ?, status = ?, version = version + 1
		WHERE id = ? AND version = ?`,
		borrower.kind, borrower.id, formatTime(lending.ExpiresAt()),
		lending.Limits().CPUCores(), lending.Limits().MemoryMiB(), lending.Limits().StorageGiB(),
		lending.Limits().InstanceCount(), lending.Limits().PublicNameCount(),
		lending.Status().String(), string(lending.ID()), lending.Version(),
	)
	if err != nil {
		return mapBusyError(fmt.Errorf("save lending: %w", err))
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count saved lendings: %w", err)
	}

	if rows == 1 {
		return nil
	}

	var exists int

	err = t.tx.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM lending_lendings WHERE id = ?)", string(lending.ID()),
	).Scan(&exists)
	if err != nil {
		return mapBusyError(fmt.Errorf("check lending after failed save: %w", err))
	}

	if exists == 0 {
		return domain.ErrNotFound
	}

	return domain.ErrVersionConflict
}

func (*transaction) Usage(context.Context, domain.ID) (domain.Resources, error) {
	return domain.NewResources(0, 0, 0, 0, 0)
}

func isConstraintError(err error) bool {
	var sqliteError *sqlite.Error
	if !errors.As(err, &sqliteError) {
		return false
	}

	return sqliteError.Code()&0xff == sqlite3.SQLITE_CONSTRAINT
}

// mapBusyError は別の書き込みと重なった SQLite のエラーを版の競合として扱い、再試行させる。
func mapBusyError(err error) error {
	if database.IsBusy(err) {
		return domain.ErrVersionConflict
	}

	return err
}

func (t *transaction) mapAddConstraintError(
	ctx context.Context,
	kind, id string,
) error {
	exists, err := t.borrowerHasOpenLending(ctx, kind, id)
	if err != nil {
		return err
	}

	if exists {
		return domain.ErrDuplicate
	}

	return domain.ErrVersionConflict
}

func (t *transaction) borrowerHasOpenLending(
	ctx context.Context,
	kind, id string,
) (bool, error) {
	var exists int

	err := t.tx.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM lending_lendings
		WHERE borrower_kind = ? AND borrower_id = ? AND status <> 'terminated'
	)`, kind, id).Scan(&exists)
	if err != nil {
		return false, mapBusyError(fmt.Errorf("check active lending borrower: %w", err))
	}

	return exists == 1, nil
}
