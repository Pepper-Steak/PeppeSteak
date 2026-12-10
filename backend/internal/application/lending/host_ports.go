package lending

import (
	"context"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// HostStore は提供ホストの短いトランザクションの境界。callback の失敗と commit の失敗では
// 全変更を戻す。callback を内部で再実行しない。
//
// 割当台帳（D-18）は貸出の上限・提供ホストの容量・IP を1つの集約として持つので、VM の予約
// （compute の Reserve）と提供ホストの容量の変更は同じ台帳を直列に更新する。adapter は次を守る。
//   - Find が返す提供ホストと Allocated は同じ snapshot で、Find 以降は同じ transaction の
//     Save までに、他の transaction が同じホストの予約・割当を書き込めない（書き込みロック、
//     または Save の版の照合）。ロックが取れない競合は domain.ErrVersionConflict に変換する。
//   - 予約の側もホストの Version を読んで確かめ、容量の変更と同時に確定しても、
//     容量が割当済みと予約の合計を下回る状態を残さない。
type HostStore interface {
	Transact(ctx context.Context, fn func(HostTransaction) error) error
}

// HostTransaction は提供ホストと割当・観測の読み取りを同じ snapshot で行う port。
// 外部 API を呼ばない。Worker の観測は管理 DB に保存された最後の値を読む。
type HostTransaction interface {
	// List は登録済みの全提供ホストを返す。
	List(ctx context.Context) ([]domain.ComputeHost, error)
	// Find は提供ホストを引き、更新のためにロックする。未登録なら domain.ErrHostNotFound。
	Find(ctx context.Context, id domain.HostID) (domain.ComputeHost, error)
	// Allocated はそのホストの VM（停止中、貸出終了後で削除前のものを含む）と、
	// 作成中の予約の合計を返す。
	Allocated(ctx context.Context, id domain.HostID) (domain.HostResources, error)
	// Observation は Worker が最後に保存した観測を返す。まだなければ found=false。
	Observation(
		ctx context.Context,
		id domain.HostID,
	) (observation domain.HostObservation, found bool, err error)
	// Save は Version と保存済みの版を照合し、成功時に版を1増やす。不一致は domain.ErrVersionConflict。
	Save(ctx context.Context, host domain.ComputeHost) error
}
