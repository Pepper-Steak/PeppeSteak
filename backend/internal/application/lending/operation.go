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

// Operation の対象の種類と、受付直後の状態。API と同じ表記を使う。
const (
	targetLending    = "lending"
	operationPending = "pending"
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

func operationView(
	operation *processmanager.OperationView,
	lending domain.Lending,
) processmanager.OperationView {
	names := operationStepNames(operation.Kind)

	steps := make([]processmanager.OperationStepView, 0, len(names))
	for _, name := range names {
		steps = append(steps, processmanager.OperationStepView{
			Name:   name,
			Status: operationPending,
		})
	}

	operation.TargetType = targetLending
	operation.Borrower = borrowerData(lending.Borrower())
	operation.LendingID = string(lending.ID())
	operation.Steps = steps
	operation.Failure = nil
	operation.UpdatedAt = operation.CreatedAt

	return *operation
}
