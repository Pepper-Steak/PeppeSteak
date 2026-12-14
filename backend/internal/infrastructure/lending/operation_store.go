package lending

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	lendingsql "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/lending/sqlc"
)

var errReceiptActorMismatch = errors.New(
	"lending operation receipt actor does not match operation requester",
)

func (t *transaction) FindReceipt(
	ctx context.Context,
	actorID, key string,
) (processmanager.Receipt, bool, error) {
	row, err := t.queries.FindOperationReceipt(ctx, lendingsql.FindOperationReceiptParams{
		ActorID: actorID, IdempotencyKey: key,
	})
	if errors.Is(err, sql.ErrNoRows) {
		var receipt processmanager.Receipt

		return receipt, false, nil
	}

	if err != nil {
		return processmanager.Receipt{}, false, mapBusyError(
			fmt.Errorf("find lending operation receipt: %w", err),
		)
	}

	parsedTime, err := parseTime(row.CreatedAt)
	if err != nil {
		return processmanager.Receipt{}, false, fmt.Errorf("parse lending operation time: %w", err)
	}

	receipt := processmanager.Receipt{
		ActorID: row.ActorID,
		Key:     row.IdempotencyKey,
		Request: processmanager.RequestIdentity(row.RequestIdentity),
		Operation: processmanager.OperationView{
			ID:          row.OperationID,
			Kind:        row.Kind,
			TargetType:  processmanager.TargetLending,
			TargetID:    row.TargetID,
			Borrower:    processmanager.BorrowerData{Kind: "", ID: ""},
			LendingID:   "",
			RequestedBy: row.ActorID,
			Status:      row.Status,
			Steps:       []processmanager.OperationStepView{},
			Failure:     nil,
			CreatedAt:   parsedTime,
			UpdatedAt:   parsedTime,
		},
	}

	return receipt, true, nil
}

func (t *transaction) FindOperation(
	ctx context.Context,
	id string,
) (processmanager.OperationView, error) {
	row, err := t.queries.FindOperation(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return processmanager.OperationView{}, app.ErrOperationNotFound
	}

	if err != nil {
		return processmanager.OperationView{}, mapBusyError(
			fmt.Errorf("find lending operation: %w", err),
		)
	}

	parsedTime, err := parseTime(row.CreatedAt)
	if err != nil {
		return processmanager.OperationView{}, fmt.Errorf("parse lending operation time: %w", err)
	}

	operation := processmanager.OperationView{
		ID:          row.ID,
		Kind:        row.Kind,
		TargetType:  processmanager.TargetLending,
		TargetID:    row.TargetID,
		Borrower:    processmanager.BorrowerData{Kind: "", ID: ""},
		LendingID:   "",
		RequestedBy: row.ActorID,
		Status:      row.Status,
		Steps:       []processmanager.OperationStepView{},
		Failure:     nil,
		CreatedAt:   parsedTime,
		UpdatedAt:   parsedTime,
	}

	return operation, nil
}

func (t *transaction) HasUnfinishedOperation(ctx context.Context, id domain.ID) (bool, error) {
	exists, err := t.queries.HasUnfinishedOperation(ctx, string(id))
	if err != nil {
		return false, mapBusyError(fmt.Errorf("check pending lending operation: %w", err))
	}

	return exists, nil
}

func (t *transaction) AddReceipt(ctx context.Context, receipt *processmanager.Receipt) error {
	operation := receipt.Operation

	createdAt := formatTime(operation.CreatedAt)
	if receipt.ActorID != operation.RequestedBy {
		return errReceiptActorMismatch
	}

	err := t.queries.AddOperation(ctx, lendingsql.AddOperationParams{
		ID: operation.ID, ActorID: operation.RequestedBy, Kind: operation.Kind,
		TargetID: operation.TargetID, Status: operation.Status, CreatedAt: createdAt,
	})
	if err != nil {
		if isConstraintError(err) {
			return domain.ErrVersionConflict
		}

		return mapBusyError(fmt.Errorf("insert lending operation: %w", err))
	}

	err = t.queries.AddOperationReceipt(ctx, lendingsql.AddOperationReceiptParams{
		ActorID: receipt.ActorID, IdempotencyKey: receipt.Key, OperationID: operation.ID,
		Kind: operation.Kind, TargetID: operation.TargetID, Status: operation.Status,
		CreatedAt: createdAt, RequestIdentity: string(receipt.Request),
	})
	if err != nil {
		if isConstraintError(err) {
			return domain.ErrVersionConflict
		}

		return mapBusyError(fmt.Errorf("insert lending operation receipt: %w", err))
	}

	return nil
}
