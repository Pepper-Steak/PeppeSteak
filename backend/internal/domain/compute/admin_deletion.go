package compute

import "errors"

// LendingProgress は VM が属する貸出が終わったかどうか。貸出コンテキストの状態の表記は持ち込まない。
type LendingProgress int

const (
	// LendingOngoing は貸出がまだ終了していないことを表す。
	LendingOngoing LendingProgress = iota
	// LendingEnded は貸出が終了済みであることを表す。
	LendingEnded
)

// ErrLendingNotTerminated は、終了していない貸出の VM を貸し手が削除しようとしたことを表す。
var ErrLendingNotTerminated = errors.New("instance's lending is not terminated")

// CheckAdminDeletion は貸し手による削除の依頼を受け付けられるかを確かめる。状態は変えない。
// 貸出が終了したかの判定は呼び出し側が貸出コンテキストの契約で行い、結果だけを受け取る。
// 貸し手の削除は、終了した貸出に残った VM だけが対象になる（D-46）。
// 作成が止まった VM は借り手の削除と同じ規則で受け付ける。その判断は削除の適用時に行う。
func (i *Instance) CheckAdminDeletion(lending LendingProgress) error {
	if lending != LendingEnded {
		return ErrLendingNotTerminated
	}

	switch i.state.Lifecycle {
	case LifecycleCreating, LifecycleAwaitingFirstBoot, LifecycleReady:
		return nil
	default:
		return ErrState
	}
}
