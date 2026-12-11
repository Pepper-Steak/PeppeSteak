package lending

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

var errReceiptActorMismatch = errors.New(
	"lending operation receipt actor does not match operation requester",
)

func (t *transaction) FindReceipt(
	ctx context.Context,
	actorID, key string,
) (processmanager.Receipt, bool, error) {
	var (
		receipt         processmanager.Receipt
		createdAt       string
		requestIdentity string
	)

	err := t.tx.QueryRowContext(ctx, `SELECT actor_id, idempotency_key, operation_id,
		kind, target_id, status, created_at, request_identity
		FROM lending_operation_receipts WHERE actor_id = ? AND idempotency_key = ?`,
		actorID, key,
	).Scan(
		&receipt.ActorID, &receipt.Key, &receipt.Operation.ID, &receipt.Operation.Kind,
		&receipt.Operation.TargetID, &receipt.Operation.Status, &createdAt, &requestIdentity,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return receipt, false, nil
	}

	if err != nil {
		return processmanager.Receipt{}, false, mapBusyError(
			fmt.Errorf("find lending operation receipt: %w", err),
		)
	}

	parsedTime, err := parseTime(createdAt)
	if err != nil {
		return processmanager.Receipt{}, false, fmt.Errorf("parse lending operation time: %w", err)
	}

	receipt.Request = processmanager.RequestIdentity(requestIdentity)
	receipt.Operation.TargetType = "lending"
	receipt.Operation.RequestedBy = receipt.ActorID
	receipt.Operation.CreatedAt = parsedTime
	receipt.Operation.UpdatedAt = parsedTime

	return receipt, true, nil
}

func (t *transaction) FindOperation(
	ctx context.Context,
	id string,
) (processmanager.OperationView, error) {
	var (
		operation processmanager.OperationView
		createdAt string
	)

	err := t.tx.QueryRowContext(ctx, `SELECT id, actor_id, kind, target_id, status, created_at
		FROM lending_operations WHERE id = ?`, id).Scan(
		&operation.ID, &operation.RequestedBy, &operation.Kind, &operation.TargetID,
		&operation.Status, &createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return processmanager.OperationView{}, app.ErrOperationNotFound
	}

	if err != nil {
		return processmanager.OperationView{}, mapBusyError(
			fmt.Errorf("find lending operation: %w", err),
		)
	}

	parsedTime, err := parseTime(createdAt)
	if err != nil {
		return processmanager.OperationView{}, fmt.Errorf("parse lending operation time: %w", err)
	}

	operation.TargetType = "lending"
	operation.CreatedAt = parsedTime
	operation.UpdatedAt = parsedTime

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

func (t *transaction) AddReceipt(ctx context.Context, receipt *processmanager.Receipt) error {
	operation := receipt.Operation

	createdAt := formatTime(operation.CreatedAt)
	if receipt.ActorID != operation.RequestedBy {
		return errReceiptActorMismatch
	}

	_, err := t.tx.ExecContext(
		ctx,
		`INSERT INTO lending_operations
		(id, actor_id, kind, target_id, status, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		operation.ID,
		operation.RequestedBy,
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
		(actor_id, idempotency_key, operation_id, kind, target_id, status, created_at,
		request_identity)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		receipt.ActorID, receipt.Key, operation.ID, operation.Kind, operation.TargetID,
		operation.Status, createdAt, receipt.Request,
	)
	if err != nil {
		if isConstraintError(err) {
			return domain.ErrVersionConflict
		}

		return mapBusyError(fmt.Errorf("insert lending operation receipt: %w", err))
	}

	return nil
}
