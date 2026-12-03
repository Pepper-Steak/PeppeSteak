package lending

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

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

func (t *transaction) HasUnfinishedOperation(ctx context.Context, id domain.ID) (bool, error) {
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
