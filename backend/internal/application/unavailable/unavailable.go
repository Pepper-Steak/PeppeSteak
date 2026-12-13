// Package unavailable は、まだ実装をつないでいない port の代わりに組み立てで渡す値を定義する。
// nil を渡して各ユースケースで確かめる代わりに、未接続であることを組み立ての場所で明示する。
// どの操作も 501（apperror.KindUnavailable）を返す。コンテキストに属さないので apperror と同じ位置に置く。
package unavailable

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

// Store はトランザクションを開始できない保存の port。Transact を1つだけ持つ port を満たす。
type Store[Tx any] struct {
	// Reason は 501 の応答に載せる、未接続の理由。
	Reason string
}

// Transact は fn を呼ばずに 501 を返す。
func (s Store[Tx]) Transact(context.Context, func(Tx) error) error {
	return apperror.NotImplemented(s.Reason)
}
