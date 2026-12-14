package processmanager

import domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/processmanager"

// Operation の対象の種類。API の OperationTarget.type と同じ表記を使う。
const (
	TargetInstance = "instance"
	TargetLending  = "lending"
	TargetEndpoint = "endpoint"
)

// StatusPending は受け付けた直後の Operation と段階の状態。各コンテキストは文字列を直書きせずに使う。
const StatusPending = string(domain.Pending)

// PendingSteps は段階の名前を、実行する順に未着手の段階へ変換する。
func PendingSteps(names ...string) []OperationStepView {
	steps := make([]OperationStepView, 0, len(names))
	for _, name := range names {
		steps = append(steps, OperationStepView{Name: name, Status: StatusPending})
	}

	return steps
}
