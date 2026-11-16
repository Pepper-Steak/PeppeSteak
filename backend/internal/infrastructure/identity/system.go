package identity

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

const randomIDBytes = 16

// SystemClock はシステムの時刻を読む。
type SystemClock struct{}

// Now は現在時刻を UTC で返す。
func (SystemClock) Now() time.Time {
	return time.Now().UTC()
}

// RandomIDs は crypto/rand を使って推測しにくい ID を生成する。
type RandomIDs struct{}

// NewSSHKeyID は新しいランダムな公開鍵 ID を返す。
func (RandomIDs) NewSSHKeyID() domain.SSHKeyID {
	return domain.SSHKeyID("key_" + randomHex())
}

// randomHex は OS から乱数を取得できない場合だけ panic する。この場合は復旧できない。
func randomHex() string {
	buf := make([]byte, randomIDBytes)

	_, err := rand.Read(buf)
	if err != nil {
		panic(fmt.Sprintf("read random bytes: %v", err))
	}

	return hex.EncodeToString(buf)
}
