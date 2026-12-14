// Package system は OS の時計と乱数を application の port に渡す adapter。
// どのコンテキストにも属さない実装なので、各コンテキストの infrastructure から共有する。
package system

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

const randomTokenBytes = 16

// Clock はシステムの時刻を読む。application の clock.Clock を満たす。
type Clock struct{}

// Now は現在時刻を UTC で返す。
func (Clock) Now() time.Time {
	return time.Now().UTC()
}

// RandomToken は推測しにくい 16 バイトの乱数を16進文字列で返す。
// crypto/rand.Read はエラーを返さず、OS から乱数を得られなければプロセスを止める。
func RandomToken() string {
	var buf [randomTokenBytes]byte

	_, _ = rand.Read(buf[:])

	return hex.EncodeToString(buf[:])
}
