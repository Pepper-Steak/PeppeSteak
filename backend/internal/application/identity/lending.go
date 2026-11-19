package identity

import (
	"context"
	"time"
)

// BorrowerReference は identity が解決した個人または承認済み組織への参照。
// どちらか一方だけを設定する。API の borrowerId は両者を通して一意に解決する。
type BorrowerReference struct {
	UserID         string
	OrganizationID string
}

// LendingAccess は貸出から利用する identity の公開契約。
// 実装は要求ごとに利用者と所属を読み直し、外部 IdP への通信を行わない。
// 呼び出しは lending の transaction 開始前に完了させ、再試行ごとに読み直す。
// 同じ単一接続の DB を共有できるが、貸出の読み書きとは別の snapshot になる。
type LendingAccess interface {
	// GetMe は存在しない利用者に apperror.Unauthenticated を返す。
	GetMe(ctx context.Context, caller Principal) (MeView, error)
	// ResolveBorrower は登録済み個人か承認済み組織を返す。不明・未承認は NotFound。
	ResolveBorrower(ctx context.Context, id string) (BorrowerReference, error)
	// ActiveOrganizationIDs は now 時点で有効な所属だけを返す（D-78、D-80）。
	ActiveOrganizationIDs(ctx context.Context, userID string, now time.Time) ([]string, error)
}
