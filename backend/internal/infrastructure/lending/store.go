package lending

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const lendingColumns = `id, borrower_kind, borrower_id, expires_at, cpu_cores,
	memory_mib, storage_gib, instance_count, public_name_count, status, version`

var (
	errUnknownBorrowerKind  = errors.New("unknown borrower kind")
	errUnknownLendingStatus = errors.New("unknown lending status")
)

type borrowerPersistence struct {
	kind string
	id   string
}

// Store implements lending persistence with short SQLite transactions.
type Store struct {
	db *sql.DB
}

// NewStore creates a lending store over the shared management database.
func NewStore(db *sql.DB) *Store { return &Store{db: db} }

// Transact runs a callback in one SQLite transaction and rolls it back on failure.
func (s *Store) Transact(ctx context.Context, fn func(app.Transaction) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return mapBusyError(fmt.Errorf("begin lending transaction: %w", err))
	}

	err = fn(&transaction{tx: tx})
	if err != nil {
		rollbackErr := tx.Rollback()
		if rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			return errors.Join(
				mapBusyError(err),
				fmt.Errorf("rollback lending transaction: %w", rollbackErr),
			)
		}

		return mapBusyError(err)
	}

	err = tx.Commit()
	if err != nil {
		rollbackErr := tx.Rollback()
		if rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(
				err,
				fmt.Errorf("rollback lending transaction after commit failure: %w", rollbackErr),
			)
		}

		return mapBusyError(fmt.Errorf("commit lending transaction: %w", err))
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

	exists, err := t.hasActiveBorrower(ctx, borrower.kind, borrower.id)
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

func (t *transaction) FindReceipt(
	ctx context.Context,
	actorID, key string,
) (app.Receipt, bool, error) {
	var (
		receipt   app.Receipt
		createdAt string
	)

	err := t.tx.QueryRowContext(ctx, `SELECT actor_id, idempotency_key, operation_id,
		kind, target_id, status, created_at
		FROM lending_operation_receipts WHERE actor_id = ? AND idempotency_key = ?`,
		actorID, key,
	).Scan(
		&receipt.Operation.ActorID, &receipt.Key, &receipt.Operation.ID, &receipt.Operation.Kind,
		&receipt.Operation.TargetID, &receipt.Operation.Status, &createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return app.Receipt{
			Key: "",
			Operation: app.OperationRecord{
				ID:        "",
				ActorID:   "",
				Kind:      "",
				TargetID:  "",
				Status:    "",
				CreatedAt: time.Time{},
			},
		}, false, nil
	}

	if err != nil {
		return app.Receipt{}, false, mapBusyError(
			fmt.Errorf("find lending operation receipt: %w", err),
		)
	}

	parsedTime, err := parseTime(createdAt)
	if err != nil {
		return app.Receipt{}, false, fmt.Errorf("parse lending operation time: %w", err)
	}

	receipt.Operation.CreatedAt = parsedTime

	return receipt, true, nil
}

func (t *transaction) FindOperation(ctx context.Context, id string) (app.OperationRecord, error) {
	var (
		operation app.OperationRecord
		createdAt string
	)

	err := t.tx.QueryRowContext(ctx, `SELECT id, actor_id, kind, target_id, status, created_at
		FROM lending_operations WHERE id = ?`, id).Scan(
		&operation.ID, &operation.ActorID, &operation.Kind, &operation.TargetID,
		&operation.Status, &createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return app.OperationRecord{}, app.ErrOperationNotFound
	}

	if err != nil {
		return app.OperationRecord{}, mapBusyError(fmt.Errorf("find lending operation: %w", err))
	}

	parsedTime, err := parseTime(createdAt)
	if err != nil {
		return app.OperationRecord{}, fmt.Errorf("parse lending operation time: %w", err)
	}

	operation.CreatedAt = parsedTime

	return operation, nil
}

func (t *transaction) HasPendingOperation(ctx context.Context, id domain.ID) (bool, error) {
	var exists int

	err := t.tx.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM lending_operations
		WHERE target_id = ? AND status IN ('pending', 'running')
	)`, string(id)).Scan(&exists)
	if err != nil {
		return false, mapBusyError(fmt.Errorf("check pending lending operation: %w", err))
	}

	return exists == 1, nil
}

func (t *transaction) AddReceipt(ctx context.Context, receipt app.Receipt) error {
	operation := receipt.Operation
	createdAt := formatTime(operation.CreatedAt)

	_, err := t.tx.ExecContext(
		ctx,
		`INSERT INTO lending_operations
		(id, actor_id, kind, target_id, status, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		operation.ID,
		operation.ActorID,
		operation.Kind,
		operation.TargetID,
		operation.Status,
		createdAt,
	)
	if err != nil {
		if isConstraintError(err) {
			return domain.ErrVersionConflict
		}

		return mapBusyError(fmt.Errorf("insert lending operation: %w", err))
	}

	_, err = t.tx.ExecContext(ctx, `INSERT INTO lending_operation_receipts
		(actor_id, idempotency_key, operation_id, kind, target_id, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		operation.ActorID, receipt.Key, operation.ID, operation.Kind, operation.TargetID,
		operation.Status, createdAt,
	)
	if err != nil {
		if isConstraintError(err) {
			return domain.ErrVersionConflict
		}

		return mapBusyError(fmt.Errorf("insert lending operation receipt: %w", err))
	}

	return nil
}

func scanLending(scanner interface{ Scan(dest ...any) error }) (domain.Lending, error) {
	var (
		id, borrowerKind, borrowerID, expiresAt, status                          string
		cpuCores, memoryMiB, storageGiB, instanceCount, publicNameCount, version int
	)

	err := scanner.Scan(
		&id, &borrowerKind, &borrowerID, &expiresAt, &cpuCores, &memoryMiB,
		&storageGiB, &instanceCount, &publicNameCount, &status, &version,
	)
	if err != nil {
		return domain.Lending{}, err
	}

	var (
		userID         domain.UserID
		organizationID domain.OrganizationID
	)

	switch borrowerKind {
	case "user":
		userID = domain.UserID(borrowerID)
	case "organization":
		organizationID = domain.OrganizationID(borrowerID)
	default:
		return domain.Lending{}, fmt.Errorf("%w: %q", errUnknownBorrowerKind, borrowerKind)
	}

	borrower, err := domain.NewBorrower(userID, organizationID)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("restore lending borrower: %w", err)
	}

	limits, err := domain.NewResources(
		cpuCores,
		memoryMiB,
		storageGiB,
		instanceCount,
		publicNameCount,
	)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("restore lending limits: %w", err)
	}

	parsedExpiry, err := parseTime(expiresAt)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("parse lending expiry: %w", err)
	}

	parsedStatus, err := parseStatus(status)
	if err != nil {
		return domain.Lending{}, err
	}

	lending, err := domain.Restore(
		domain.ID(id),
		borrower,
		parsedExpiry,
		limits,
		parsedStatus,
		version,
	)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("restore lending: %w", err)
	}

	return lending, nil
}

func borrowerColumns(borrower domain.Borrower) borrowerPersistence {
	if borrower.UserID() != "" {
		return borrowerPersistence{kind: "user", id: string(borrower.UserID())}
	}

	return borrowerPersistence{kind: "organization", id: string(borrower.OrganizationID())}
}

func parseStatus(value string) (domain.Status, error) {
	switch value {
	case domain.Active.String():
		return domain.Active, nil
	case domain.Paused.String():
		return domain.Paused, nil
	case domain.Terminating.String():
		return domain.Terminating, nil
	case domain.Terminated.String():
		return domain.Terminated, nil
	default:
		return 0, fmt.Errorf("%w: %q", errUnknownLendingStatus, value)
	}
}

func formatTime(value time.Time) string { return value.UTC().Format(time.RFC3339Nano) }

func parseTime(value string) (time.Time, error) {
	parsedTime, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse RFC3339 time: %w", err)
	}

	return parsedTime, nil
}

func isConstraintError(err error) bool {
	var sqliteError *sqlite.Error
	if !errors.As(err, &sqliteError) {
		return false
	}

	return sqliteError.Code()&0xff == sqlite3.SQLITE_CONSTRAINT
}

func mapBusyError(err error) error {
	var sqliteError *sqlite.Error
	if !errors.As(err, &sqliteError) {
		return err
	}

	switch sqliteError.Code() & 0xff {
	case sqlite3.SQLITE_BUSY, sqlite3.SQLITE_LOCKED:
		return domain.ErrVersionConflict
	default:
		return err
	}
}

func (t *transaction) mapAddConstraintError(
	ctx context.Context,
	kind, id string,
) error {
	exists, err := t.hasActiveBorrower(ctx, kind, id)
	if err != nil {
		return err
	}

	if exists {
		return domain.ErrDuplicate
	}

	return domain.ErrVersionConflict
}

func (t *transaction) hasActiveBorrower(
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
