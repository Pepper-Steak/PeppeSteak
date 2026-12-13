// Package retry は保存時の競合を読み直して再試行する手順を定義する（D-36）。
// コンテキストに属さないので apperror・outcome と同じ位置に置く。
package retry

import (
	"context"
	"errors"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

// MaxAttempts は競合したときに試す回数の上限。
const MaxAttempts = 3

// OnConflict は attempt を最大 MaxAttempts 回呼ぶ。errors.Is(err, conflict) のときだけ再試行し、
// それ以外の結果はそのまま返す。毎回競合したときは apperror.ConcurrentUpdate を返す。
// 読み直しや時刻の取り直しは attempt の中で行う。
func OnConflict[T any](conflict error, attempt func() (T, error)) (T, error) {
	for range MaxAttempts {
		result, err := attempt()
		if !errors.Is(err, conflict) {
			return result, err
		}
	}

	var zero T

	return zero, apperror.ConcurrentUpdate()
}

// Run は結果を返さない attempt を OnConflict と同じ規則で再試行する。
func Run(conflict error, attempt func() error) error {
	_, err := OnConflict(conflict, func() (struct{}, error) {
		return struct{}{}, attempt()
	})

	return err
}

// Transactor は fn を1つのトランザクションで実行する保存の port。各コンテキストの Store が満たす。
type Transactor[Tx any] interface {
	Transact(ctx context.Context, fn func(Tx) error) error
}

// InTransaction は fn を store のトランザクションで実行し、その結果を返す。
// conflict で失敗したときは OnConflict と同じ規則で、新しいトランザクションから読み直して再試行する。
func InTransaction[Tx, T any](
	ctx context.Context,
	store Transactor[Tx],
	conflict error,
	fn func(Tx) (T, error),
) (T, error) {
	return OnConflict(conflict, func() (T, error) {
		var result T

		err := store.Transact(ctx, func(tx Tx) error {
			var fnErr error

			result, fnErr = fn(tx)

			return fnErr
		})
		if err != nil {
			var zero T

			return zero, err
		}

		return result, nil
	})
}
