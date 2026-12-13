package identity

import (
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/system"
)

// RandomIDs は crypto/rand を使って推測しにくい ID を生成する。
type RandomIDs struct{}

// NewSSHKeyID は新しいランダムな公開鍵 ID を返す。
func (RandomIDs) NewSSHKeyID() domain.SSHKeyID {
	return domain.SSHKeyID("key_" + randomHex())
}

func randomHex() string { return system.RandomToken() }
