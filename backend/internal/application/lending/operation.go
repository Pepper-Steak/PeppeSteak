package lending

import (
	"time"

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
	minIdempotencyKeyLength = 8
	maxIdempotencyKeyLength = 128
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

// OperationFailureView は処理が止まった段階と公開用の理由を表す。
type OperationFailureView struct {
	Step string
	Code string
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
	Failure     *OperationFailureView
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Receipt は依頼キーと受付時の Operation の記録。Worker の進捗更新で上書きしない。
// 依頼者は Operation.ActorID で、依頼者とキーの組で一意になる。
type Receipt struct {
	Key       string
	Operation OperationRecord
}

// operationStepNames は貸出の状態変更の段階を、実行する順に返す。
// 順序は docs/architecture/architecture.md の処理の流れに従う。
func operationStepNames(kind string) []string {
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
	names := operationStepNames(record.Kind)

	steps := make([]OperationStepView, 0, len(names))
	for _, name := range names {
		steps = append(steps, OperationStepView{
			Name:   name,
			Status: operationPending,
		})
	}

	return OperationView{
		ID:          record.ID,
		Kind:        record.Kind,
		TargetType:  targetLending,
		TargetID:    record.TargetID,
		Borrower:    borrowerData(lending.Borrower()),
		LendingID:   string(lending.ID()),
		RequestedBy: record.ActorID,
		Status:      record.Status,
		Steps:       steps,
		Failure:     nil,
		CreatedAt:   record.CreatedAt,
		UpdatedAt:   record.CreatedAt,
	}
}
