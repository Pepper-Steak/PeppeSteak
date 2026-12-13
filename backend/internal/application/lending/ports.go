// Package lending は貸出照会・管理のユースケースと永続化の契約を定義する。
package lending

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/authorization"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// Store は短いトランザクションの境界。callback の失敗と commit の失敗では全変更を戻す。
// 読み取りも同じ snapshot で実行する。callback を内部で再実行しない。
// snapshot はこの Transaction による貸出・使用量・処理記録の操作が対象。
// identity の読み取りは開始前に完了し、callback 内で別の DB 接続を取得しない。
// 書き込み競合・冪等性キーの一意制約競合は domain.ErrVersionConflict に変換する。
type Store interface {
	Transact(ctx context.Context, fn func(Transaction) error) error
}

// Transaction は貸出と処理受付記録を同時に保存する port。外部 API を呼ばない。
type Transaction interface {
	processmanager.AcceptanceStore
	List(ctx context.Context) ([]domain.Lending, error)
	Find(ctx context.Context, id domain.ID) (domain.Lending, error)
	// Add は個人・組織の種別と ID ごとに未終了の貸出を一意にする。
	// paused・terminating・期限切れも未終了に含め、重複は domain.ErrDuplicate。
	Add(ctx context.Context, lending domain.Lending) error
	// Save は Version と保存済みの版を照合し、成功時に版を1増やす。
	Save(ctx context.Context, lending domain.Lending) error
	// Usage は割当台帳の予約・使用中・保留中を含む使用量を返す。
	Usage(ctx context.Context, id domain.ID) (domain.Resources, error)
	// FindOperation は依頼者を問わずに引く。未登録なら ErrOperationNotFound。
	// 誰に返すかは application が借り手から判定する。
	FindOperation(ctx context.Context, id string) (processmanager.OperationView, error)
	// HasUnfinishedOperation は対象に pending/running の Operation があれば true。
	HasUnfinishedOperation(ctx context.Context, id domain.ID) (bool, error)
}

// Access は貸出が identity から読む、呼び出し元の役割と借り手の情報。identity が実装する。
// 実装は要求ごとに利用者と所属を読み直し、外部 IdP への通信を行わない。
// 呼び出しは貸出の transaction 開始前に完了させ、再試行ごとに読み直す。
// 同じ単一接続の DB を共有できるが、貸出の読み書きとは別の snapshot になる。
type Access interface {
	authorization.Lenders
	// VerifyBorrower は登録済み個人か承認済み組織であることを確かめる。不明・未承認は NotFound。
	VerifyBorrower(ctx context.Context, borrower appactor.BorrowerReference) error
	// ActingBorrower は userID が borrowerID の借り手として操作できるときに参照を返す。
	// 本人か、now 時点で所属が有効な組織に限る（D-78、D-80）。それ以外は NotFound。
	ActingBorrower(
		ctx context.Context,
		userID, borrowerID string,
		now time.Time,
	) (appactor.BorrowerReference, error)
}

// Clock は現在時刻を提供する。
type Clock = clock.Clock

// IDGenerator は貸出と Operation の ID を生成する。
type IDGenerator interface {
	NewLendingID() domain.ID
	NewOperationID() OperationID
}
