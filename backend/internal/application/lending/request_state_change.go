package lending

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/idempotency"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// RequestStateChange は同一依頼の再送を照合し、貸出と Operation を原子的に保存する。
func (s *Service) RequestStateChange(
	ctx context.Context,
	caller appactor.Principal,
	lendingID, idempotencyKey string,
	action Action,
) (processmanager.OperationView, error) {
	var result processmanager.OperationView

	created := false

	err := s.transact(ctx, caller, lenderRequired, func(tx Transaction) error {
		created = false

		err := idempotency.ValidateKey(idempotencyKey)
		if err != nil {
			return err
		}

		receipt, found, err := tx.FindReceipt(ctx, caller.UserID, idempotencyKey)
		if err != nil {
			return err
		}

		if found {
			err = processmanager.ValidateReplay(
				&receipt,
				lendingRequestIdentity(action, lendingID),
				"key was used for a different request",
			)
			if err != nil {
				return err
			}

			result, err = replayAcceptedOperation(ctx, tx, &receipt.Operation, lendingID, action)

			return err
		}

		result, err = s.acceptStateChange(ctx, tx, caller, lendingID, idempotencyKey, action)
		created = err == nil

		return err
	})
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if created {
		appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
			Action: string(action),
			Target: lendingID,
			Result: outcome.Success(),
			Reason: auditReasonNormal,
		})
	}

	return result, nil
}

// replayAcceptedOperation は同じキーの再送に、受付時の Operation を返す。別の依頼に使われたキーは拒否する。
func replayAcceptedOperation(
	ctx context.Context,
	tx Transaction,
	accepted *processmanager.OperationView,
	lendingID string,
	action Action,
) (processmanager.OperationView, error) {
	if accepted.Kind != string(action) || accepted.TargetID != lendingID {
		return processmanager.OperationView{}, apperror.Invalid(
			"Idempotency-Key",
			apperror.CodeIdempotencyMismatch,
			"key was used for a different request",
		)
	}

	lending, err := tx.Find(ctx, domain.ID(lendingID))
	if err != nil {
		return processmanager.OperationView{}, err
	}

	return operationView(accepted, lending), nil
}

func (s *Service) acceptStateChange(
	ctx context.Context,
	tx Transaction,
	caller appactor.Principal,
	lendingID, idempotencyKey string,
	action Action,
) (processmanager.OperationView, error) {
	lending, err := tx.Find(ctx, domain.ID(lendingID))
	if err != nil {
		return processmanager.OperationView{}, err
	}

	hasUnfinishedOperation, err := tx.HasUnfinishedOperation(ctx, lending.ID())
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if hasUnfinishedOperation {
		return processmanager.OperationView{}, apperror.New(
			apperror.KindConflict,
			"lending.operation_in_progress",
			"an operation is still pending or running",
		)
	}

	now := s.clock.Now()

	changed, err := applyStateChange(lending, action, now)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	operation := processmanager.OperationView{
		ID:          string(s.ids.NewOperationID()),
		Kind:        string(action),
		TargetType:  targetLending,
		TargetID:    lendingID,
		Borrower:    borrowerData(changed.Borrower()),
		LendingID:   string(changed.ID()),
		RequestedBy: caller.UserID,
		Status:      processmanager.StatusPending,
		Steps:       []processmanager.OperationStepView{},
		Failure:     nil,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}
	if operation.ID == "" {
		return processmanager.OperationView{}, errInvalidOperationID
	}

	operation = operationView(&operation, changed)

	err = tx.Save(ctx, changed)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	receipt := processmanager.Receipt{
		ActorID:   caller.UserID,
		Key:       idempotencyKey,
		Request:   lendingRequestIdentity(action, lendingID),
		Operation: operation,
	}

	err = tx.AddReceipt(ctx, &receipt)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	return operation, nil
}

func lendingRequestIdentity(action Action, lendingID string) processmanager.RequestIdentity {
	return processmanager.NewRequestIdentity("lending", string(action), lendingID)
}

func applyStateChange(
	lending domain.Lending,
	action Action,
	now time.Time,
) (domain.Lending, error) {
	switch action {
	case Pause:
		return lending.Pause(now)
	case Resume:
		return lending.Resume(now)
	case Terminate:
		return lending.Terminate()
	default:
		return domain.Lending{}, apperror.Invalid(
			"action",
			"lending.invalid_action",
			"unknown lending action",
		)
	}
}
