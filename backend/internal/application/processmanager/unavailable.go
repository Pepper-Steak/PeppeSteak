package processmanager

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
)

// UnavailableDetails は Operation の詳細を読む adapter をつなぐまで組み立てで渡す。501 を返す。
type UnavailableDetails struct{}

// FindOperation は 501 を返す。
func (UnavailableDetails) FindOperation(
	context.Context,
	appactor.Principal,
	string,
) (OperationView, bool, error) {
	return OperationView{}, false, unavailable()
}

// UnavailableOperations は共通の保存先をつなぐまで組み立てで渡す Store。どの読み取りも 501 を返す。
type UnavailableOperations struct{}

// FindOperationRecord は 501 を返す。
func (UnavailableOperations) FindOperationRecord(
	context.Context,
	string,
) (OperationView, bool, error) {
	return OperationView{}, false, unavailable()
}

// ListOperations は 501 を返す。
func (UnavailableOperations) ListOperations(
	context.Context,
	BorrowerData,
) ([]OperationView, error) {
	return nil, unavailable()
}

// ListAllOperations は 501 を返す。
func (UnavailableOperations) ListAllOperations(
	context.Context,
	OperationFilter,
) ([]OperationView, error) {
	return nil, unavailable()
}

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
