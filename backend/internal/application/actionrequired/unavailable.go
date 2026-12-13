package actionrequired

import (
	"context"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/actionrequired"
)

// UnavailableStore は要対応の材料を読む adapter をつなぐまで組み立てで渡す。
type UnavailableStore struct{}

// Load は 501 を返す。
func (UnavailableStore) Load(context.Context, time.Time) (*domain.Snapshot, error) {
	return nil, unavailable()
}
