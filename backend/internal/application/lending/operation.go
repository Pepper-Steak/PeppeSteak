package lending

import (
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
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

type (
	// OperationRecord is the acceptance record used by the existing lending adapter.
	OperationRecord = processmanager.AcceptanceRecord
	// OperationStepView is a step in the shared Operation snapshot.
	OperationStepView = processmanager.OperationStepView
	// OperationFailureView is the public reason associated with a stopped step.
	OperationFailureView = processmanager.OperationFailureView
	// OperationView is the shared Operation snapshot used by existing callers.
	OperationView = processmanager.OperationView
	// Receipt is the immutable acceptance receipt used by lending.
	Receipt = processmanager.Receipt
)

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
