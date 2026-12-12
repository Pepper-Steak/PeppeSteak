package lending

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	lendingsql "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/lending/sqlc"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Store implements lending persistence with short SQLite transactions.
type Store struct {
	db *sql.DB
}

// NewStore creates a lending store over the shared management database.
func NewStore(db *sql.DB) *Store { return &Store{db: db} }

// Transact runs a callback in one SQLite transaction and rolls it back on failure.
func (s *Store) Transact(ctx context.Context, fn func(app.Transaction) error) error {
	err := database.Transact(ctx, s.db, func(tx *sql.Tx) error {
		return fn(&transaction{queries: lendingsql.New(tx)})
	})
	if err != nil {
		return mapBusyError(fmt.Errorf("lending transaction: %w", err))
	}

	return nil
}

type transaction struct {
	queries *lendingsql.Queries
}

func (t *transaction) List(ctx context.Context) ([]domain.Lending, error) {
	rows, err := t.queries.ListLendings(ctx)
	if err != nil {
		return nil, mapBusyError(fmt.Errorf("list lendings: %w", err))
	}

	lendings := make([]domain.Lending, 0)

	for i := range rows {
		lending, restoreErr := restoreLending(&rows[i])
		if restoreErr != nil {
			return nil, restoreErr
		}

		lendings = append(lendings, lending)
	}

	return lendings, nil
}

func (t *transaction) Find(ctx context.Context, id domain.ID) (domain.Lending, error) {
	row, err := t.queries.FindLending(ctx, string(id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Lending{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Lending{}, mapBusyError(fmt.Errorf("find lending: %w", err))
	}

	lending, err := restoreLending(&row)
	if err != nil {
		return domain.Lending{}, err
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

	err = t.queries.AddLending(ctx, lendingsql.AddLendingParams{
		ID:           string(lending.ID()),
		BorrowerKind: borrower.kind,
		BorrowerID:   borrower.id,
		ExpiresAt:    formatTime(lending.ExpiresAt()),
		CpuCores:     int64(lending.Limits().CPUCores()),
		MemoryMib: int64(
			lending.Limits().MemoryMiB(),
		),
		StorageGib:      int64(lending.Limits().StorageGiB()),
		InstanceCount:   int64(lending.Limits().InstanceCount()),
		PublicNameCount: int64(lending.Limits().PublicNameCount()),
		Status:          lending.Status().String(),
		Version:         int64(lending.Version()),
	})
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

	rows, err := t.queries.UpdateLending(ctx, lendingsql.UpdateLendingParams{
		BorrowerKind: borrower.kind,
		BorrowerID:   borrower.id,
		ExpiresAt:    formatTime(lending.ExpiresAt()),
		CpuCores:     int64(lending.Limits().CPUCores()),
		MemoryMib: int64(
			lending.Limits().MemoryMiB(),
		),
		StorageGib:      int64(lending.Limits().StorageGiB()),
		InstanceCount:   int64(lending.Limits().InstanceCount()),
		PublicNameCount: int64(lending.Limits().PublicNameCount()),
		Status: lending.Status().
			String(),
		ID:      string(lending.ID()),
		Version: int64(lending.Version()),
	})
	if err != nil {
		return mapBusyError(fmt.Errorf("save lending: %w", err))
	}

	if rows == 1 {
		return nil
	}

	exists, err := t.queries.LendingExists(ctx, string(lending.ID()))
	if err != nil {
		return mapBusyError(fmt.Errorf("check lending after failed save: %w", err))
	}

	if !exists {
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
	exists, err := t.queries.HasOpenLendingForBorrower(ctx,
		lendingsql.HasOpenLendingForBorrowerParams{BorrowerKind: kind, BorrowerID: id},
	)
	if err != nil {
		return false, mapBusyError(fmt.Errorf("check active lending borrower: %w", err))
	}

	return exists, nil
}
