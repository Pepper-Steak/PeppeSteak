package processmanager

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
)

// UnavailableRetryStore は再試行を保存する adapter をつなぐまで組み立てで渡す。どの操作も 501 を返す。
type UnavailableRetryStore struct{}

// FindOperation は 501 を返す。
func (UnavailableRetryStore) FindOperation(
	context.Context,
	appactor.Principal,
	string,
) (OperationView, bool, error) {
	return OperationView{}, false, unavailable()
}

// TransactRetry は apply を呼ばずに 501 を返す。
func (UnavailableRetryStore) TransactRetry(context.Context, func(RetryTx) error) error {
	return unavailable()
}
