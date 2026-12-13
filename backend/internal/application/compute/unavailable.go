package compute

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

// UnavailableInventory は VM の一覧を読む adapter をつなぐまで組み立てで渡す。どの読み取りも 501 を返す。
type UnavailableInventory struct{}

// ListInstances は 501 を返す。
func (UnavailableInventory) ListInstances(
	context.Context,
	appactor.BorrowerReference,
) ([]InstanceView, error) {
	return nil, inventoryUnavailable()
}

// FindInstance は 501 を返す。
func (UnavailableInventory) FindInstance(context.Context, string) (InstanceView, error) {
	return InstanceView{}, inventoryUnavailable()
}

// ReadConnection は 501 を返す。
func (UnavailableInventory) ReadConnection(
	context.Context,
	string,
) (domain.ConnectionDetails, error) {
	return domain.ConnectionDetails{}, inventoryUnavailable()
}

// ListLendingInstances は 501 を返す。
func (UnavailableInventory) ListLendingInstances(context.Context, string) ([]InstanceView, error) {
	return nil, inventoryUnavailable()
}

// NoTemplates はテンプレートの登録先をつなぐまで組み立てで渡す。カタログは空になる。
type NoTemplates struct{}

// ListTemplates は登録済みのテンプレートがないことを返す。
func (NoTemplates) ListTemplates(context.Context) ([]domain.Template, error) {
	return nil, nil
}
