package identity

import (
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// KeyParser は OpenSSH 公開鍵の文字列をドメインの値に変換する。
// 不正な入力には domain.ErrMalformedKey、ErrPrivateKey、ErrUnsupportedKeyType のいずれかを返す。
type KeyParser interface {
	Parse(authorizedKey string) (domain.SSHPublicKey, error)
}

// Clock は現在時刻を提供する。テストでは時刻を固定できる。
type Clock interface {
	Now() time.Time
}

// IDGenerator は新しいエンティティの ID を生成する。
type IDGenerator interface {
	NewSSHKeyID() domain.SSHKeyID
}
