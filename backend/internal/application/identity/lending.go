package identity

import (
	"context"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
)

// 借り手の種別。API と application の DTO で同じ表記を使う。
const (
	// BorrowerKindUser は個人（1人の利用者）の借り手を表す。
	BorrowerKindUser = actor.BorrowerKindUser
	// BorrowerKindOrganization は組織の借り手を表す。
	BorrowerKindOrganization = actor.BorrowerKindOrganization
)

// BorrowerReference は個人または承認済み組織への参照。
// どちらか一方だけを設定する。
type BorrowerReference = actor.BorrowerReference

// LendingAccess は貸出から利用する identity の公開契約。
// 実装は要求ごとに利用者と所属を読み直し、外部 IdP への通信を行わない。
// 呼び出しは lending の transaction 開始前に完了させ、再試行ごとに読み直す。
// 同じ単一接続の DB を共有できるが、貸出の読み書きとは別の snapshot になる。
type LendingAccess interface {
	// GetMe は存在しない利用者に apperror.Unauthenticated を返す。
	GetMe(ctx context.Context, caller Principal) (MeView, error)
	// VerifyBorrower は登録済み個人か承認済み組織であることを確かめる。不明・未承認は NotFound。
	VerifyBorrower(ctx context.Context, borrower BorrowerReference) error
	// ActingBorrower は userID が borrowerID の借り手として操作できるときに参照を返す。
	// 本人か、now 時点で所属が有効な組織に限る（D-78、D-80）。それ以外は NotFound。
	ActingBorrower(
		ctx context.Context,
		userID, borrowerID string,
		now time.Time,
	) (BorrowerReference, error)
}
