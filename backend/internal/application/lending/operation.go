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

// Operation の対象の種類と、受付直後の状態。API と同じ表記を使う。
const (
	targetLending    = "lending"
	operationPending = "pending"
)

// OperationRecord は保存した Operation。借り手は対象の貸出から、段階は種類から決まる。
type OperationRecord struct {
	ID        string
	ActorID   string
	Kind      string
	TargetID  string
	Status    string
	CreatedAt time.Time
}

// OperationStepView は Operation の段階と、その進み具合。
type OperationStepView struct {
	Name   string
	Status string
}

// OperationView は Operation の読み取り結果。段階の実行と進捗管理は Worker が担う。
// Worker が進めるまで、Status と各段階は pending のまま、UpdatedAt は CreatedAt と同じになる。
type OperationView struct {
	ID          string
	Kind        string
	TargetType  string
	TargetID    string
	Borrower    BorrowerData
	LendingID   string
	RequestedBy string
	Status      string
	Steps       []OperationStepView
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Receipt は依頼キーと受付時の Operation の記録。Worker の進捗更新で上書きしない。
// 依頼者は Operation.ActorID で、依頼者とキーの組で一意になる。
type Receipt struct {
	Key       string
	Operation OperationRecord
}

// stepsOf は貸出の状態変更の段階を、実行する順に返す。
// 順序は docs/architecture/architecture.md の処理の流れに従う。
func stepsOf(kind string) []string {
	switch Action(kind) {
	case Pause:
		return []string{"remove_routes", "block_bastion", "power_off_instances"}
	case Resume:
		return []string{"restore_power", "restore_routes", "allow_bastion"}
	case Terminate:
		return []string{
			"remove_routes", "delete_dns_records", "block_bastion",
			"power_off_instances", "start_cooldown",
		}
	default:
		return nil
	}
}

func operationView(record OperationRecord, lending domain.Lending) OperationView {
	names := stepsOf(record.Kind)

	steps := make([]OperationStepView, 0, len(names))
	for _, name := range names {
		steps = append(steps, OperationStepView{Name: name, Status: operationPending})
	}

	return OperationView{
		ID: record.ID, Kind: record.Kind, TargetType: targetLending, TargetID: record.TargetID,
		Borrower: borrowerData(lending.Borrower()), LendingID: string(lending.ID()),
		RequestedBy: record.ActorID, Status: record.Status, Steps: steps,
		CreatedAt: record.CreatedAt, UpdatedAt: record.CreatedAt,
	}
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
			result, err = replay(ctx, tx, receipt.Operation, id, action)

			return err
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

// replay は同じキーの再送に、受付時の Operation を返す。別の依頼に使われたキーは拒否する。
func replay(
	ctx context.Context,
	tx Transaction,
	accepted OperationRecord,
	id string,
	action Action,
) (OperationView, error) {
	if accepted.Kind != string(action) || accepted.TargetID != id {
		return OperationView{}, apperror.Invalid(
			"Idempotency-Key",
			"request.idempotency_mismatch",
			"key was used for a different request",
		)
	}

	lending, err := tx.Find(ctx, domain.ID(id))
	if err != nil {
		return OperationView{}, err
	}

	return operationView(accepted, lending), nil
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

	operation := OperationRecord{
		ID: string(s.ids.NewOperationID()), ActorID: caller.UserID, Kind: string(action),
		TargetID: id, Status: operationPending, CreatedAt: now.UTC(),
	}
	if operation.ID == "" {
		return OperationView{}, errInvalidOperationID
	}

	err = tx.Save(ctx, changed)
	if err != nil {
		return OperationView{}, err
	}

	err = tx.AddReceipt(ctx, Receipt{Key: key, Operation: operation})
	if err != nil {
		return OperationView{}, err
	}

	return operationView(operation, changed), nil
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
