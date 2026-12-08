package lending

import (
	"context"
	"time"
	"unicode/utf8"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// RequestStateChange は同一依頼の再送を照合し、貸出と Operation を原子的に保存する。
func (s *Service) RequestStateChange(
	ctx context.Context,
	caller identity.Principal,
	lendingID, idempotencyKey string,
	action Action,
) (OperationView, error) {
	var result OperationView

	created := false

	err := s.transact(ctx, caller, "owner", func(tx Transaction) error {
		created = false

		err := ValidateIdempotencyKey(idempotencyKey)
		if err != nil {
			return err
		}

		receipt, found, err := tx.FindReceipt(ctx, caller.UserID, idempotencyKey)
		if err != nil {
			return err
		}

		if found {
			result, err = replayAcceptedOperation(ctx, tx, receipt.Operation, lendingID, action)

			return err
		}

		result, err = s.acceptStateChange(ctx, tx, caller, lendingID, idempotencyKey, action)
		created = err == nil

		return err
	})
	if err != nil {
		return OperationView{}, err
	}

	if created {
		identity.RecordRequestDecision(ctx, s.audit, s.clock, caller, identity.AuditDecision{
			Action: string(action),
			Target: lendingID,
			Result: outcome.Success(),
			Reason: auditReasonNormal,
		})
	}

	return result, nil
}

// ValidateIdempotencyKey checks the common key contract for asynchronous requests.
func ValidateIdempotencyKey(key string) error {
	length := utf8.RuneCountInString(key)
	if length < minIdempotencyKeyLength || length > maxIdempotencyKeyLength {
		return apperror.Invalid(
			"Idempotency-Key",
			"request.invalid_idempotency_key",
			"key must be 8 to 128 characters",
		)
	}

	return nil
}

// replayAcceptedOperation は同じキーの再送に、受付時の Operation を返す。別の依頼に使われたキーは拒否する。
func replayAcceptedOperation(
	ctx context.Context,
	tx Transaction,
	accepted OperationRecord,
	lendingID string,
	action Action,
) (OperationView, error) {
	if accepted.Kind != string(action) || accepted.TargetID != lendingID {
		return OperationView{}, apperror.Invalid(
			"Idempotency-Key",
			"request.idempotency_mismatch",
			"key was used for a different request",
		)
	}

	lending, err := tx.Find(ctx, domain.ID(lendingID))
	if err != nil {
		return OperationView{}, err
	}

	return operationView(accepted, lending), nil
}

func (s *Service) acceptStateChange(
	ctx context.Context,
	tx Transaction,
	caller identity.Principal,
	lendingID, idempotencyKey string,
	action Action,
) (OperationView, error) {
	lending, err := tx.Find(ctx, domain.ID(lendingID))
	if err != nil {
		return OperationView{}, err
	}

	hasUnfinishedOperation, err := tx.HasUnfinishedOperation(ctx, lending.ID())
	if err != nil {
		return OperationView{}, err
	}

	if hasUnfinishedOperation {
		return OperationView{}, apperror.New(
			apperror.KindConflict,
			"lending.operation_in_progress",
			"an operation is still pending or running",
		)
	}

	now := s.clock.Now()

	changed, err := applyStateChange(lending, action, now)
	if err != nil {
		return OperationView{}, err
	}

	operation := OperationRecord{
		ID:        string(s.ids.NewOperationID()),
		ActorID:   caller.UserID,
		Kind:      string(action),
		TargetID:  lendingID,
		Status:    operationPending,
		CreatedAt: now.UTC(),
	}
	if operation.ID == "" {
		return OperationView{}, errInvalidOperationID
	}

	err = tx.Save(ctx, changed)
	if err != nil {
		return OperationView{}, err
	}

	err = tx.AddReceipt(ctx, Receipt{
		Key:       idempotencyKey,
		Operation: operation,
	})
	if err != nil {
		return OperationView{}, err
	}

	return operationView(operation, changed), nil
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
