package lending

import (
	"context"
	"time"
	"unicode/utf8"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// OperationID は非同期処理の受付を識別する。
type OperationID string

// Action は貸し手が依頼できる状態変更。
type Action string

// 貸出の状態変更に対応する Operation の種類。
const (
	Pause     Action = "pause_lending"
	Resume    Action = "resume_lending"
	Terminate Action = "terminate_lending"
)

const (
	minKeyLength = 8
	maxKeyLength = 128
)

// OperationView は受付直後の Operation。段階の実行と進捗管理は Worker が担う。
// この API では pending と空の steps を返す。
type OperationView struct {
	ID        string
	Kind      string
	TargetID  string
	Status    string
	CreatedAt time.Time
}

// Receipt は依頼者・キーと受付時の応答の記録。Worker の進捗更新で応答を上書きしない。
type Receipt struct {
	ActorID   string
	Key       string
	Operation OperationView
}

// Change は同一依頼の再送を照合し、貸出と Operation を原子的に保存する。
func (s *Service) Change(
	ctx context.Context,
	caller identity.Principal,
	id, key string,
	action Action,
) (OperationView, error) {
	var result OperationView

	created := false

	err := s.transact(ctx, caller, "owner", func(tx Transaction) error {
		created = false

		if length := utf8.RuneCountInString(key); length < minKeyLength || length > maxKeyLength {
			return apperror.Invalid(
				"Idempotency-Key",
				"request.invalid_idempotency_key",
				"key must be 8 to 128 characters",
			)
		}

		receipt, found, err := tx.FindReceipt(ctx, caller.UserID, key)
		if err != nil {
			return err
		}

		if found {
			if receipt.Operation.Kind != string(action) || receipt.Operation.TargetID != id {
				return apperror.Invalid(
					"Idempotency-Key",
					"request.idempotency_mismatch",
					"key was used for a different request",
				)
			}

			result = receipt.Operation

			return nil
		}

		result, err = s.acceptChange(ctx, tx, caller, id, key, action)
		created = err == nil

		return err
	})
	if err != nil {
		return OperationView{}, err
	}

	if created {
		s.record(ctx, caller, string(action), id, "success", "")
	}

	return result, nil
}

func (s *Service) acceptChange(
	ctx context.Context,
	tx Transaction,
	caller identity.Principal,
	id, key string,
	action Action,
) (OperationView, error) {
	lending, err := tx.Find(ctx, domain.ID(id))
	if err != nil {
		return OperationView{}, err
	}

	busy, err := tx.HasPendingOperation(ctx, lending.ID())
	if err != nil {
		return OperationView{}, err
	}

	if busy {
		return OperationView{}, apperror.New(
			apperror.KindConflict,
			"lending.operation_in_progress",
			"an operation is still pending or running",
		)
	}

	now := s.clock.Now()

	changed, err := changeLending(lending, action, now)
	if err != nil {
		return OperationView{}, err
	}

	operation := OperationView{
		ID: string(s.ids.NewOperationID()), Kind: string(action), TargetID: id,
		Status: "pending", CreatedAt: now.UTC(),
	}
	if operation.ID == "" {
		return OperationView{}, errInvalidOperationID
	}

	err = tx.Save(ctx, changed)
	if err != nil {
		return OperationView{}, err
	}

	err = tx.AddReceipt(ctx, Receipt{ActorID: caller.UserID, Key: key, Operation: operation})
	if err != nil {
		return OperationView{}, err
	}

	return operation, nil
}

func changeLending(lending domain.Lending, action Action, now time.Time) (domain.Lending, error) {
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
