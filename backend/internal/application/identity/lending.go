package identity

import (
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
