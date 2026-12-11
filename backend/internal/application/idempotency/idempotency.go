// Package idempotency は非同期の依頼に付ける Idempotency-Key の共通の契約を定義する。
// コンテキストに属さないので apperror・outcome と同じ位置に置く。
package idempotency

import (
	"unicode/utf8"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

const (
	minKeyLength = 8
	maxKeyLength = 128
)

// ValidateKey は Idempotency-Key が 8〜128 文字であることを確かめる。
func ValidateKey(key string) error {
	length := utf8.RuneCountInString(key)
	if length < minKeyLength || length > maxKeyLength {
		return apperror.Invalid(
			"Idempotency-Key",
			"request.invalid_idempotency_key",
			"key must be 8 to 128 characters",
		)
	}

	return nil
}
