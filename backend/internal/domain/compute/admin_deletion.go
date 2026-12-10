package compute

import "errors"

// LendingTerminated は貸出が終了済みであることを表す状態の値。貸出コンテキストの表記と同じ。
const LendingTerminated = "terminated"

// ErrLendingNotTerminated は、終了していない貸出の VM を貸し手が削除しようとしたことを表す。
var ErrLendingNotTerminated = errors.New("instance's lending is not terminated")

// CheckAdminDeletion は貸し手による削除の依頼を受け付けられるかを確かめる。状態は変えない。
// 貸し手の削除は、終了した貸出に残った VM だけが対象になる（D-46）。
// 作成が止まった VM は借り手の削除と同じ規則で受け付ける。その判断は削除の適用時に行う。
func (i *Instance) CheckAdminDeletion(lendingStatus string) error {
	if lendingStatus != LendingTerminated {
		return ErrLendingNotTerminated
	}

	switch i.state.Lifecycle {
	case LifecycleCreating, LifecycleAwaitingFirstBoot, LifecycleReady:
		return nil
	default:
		return ErrState
	}
}
