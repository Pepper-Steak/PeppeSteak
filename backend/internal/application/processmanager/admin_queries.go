package processmanager

import (
	"context"
	"errors"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/authorization"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/processmanager"
)

// ErrInvalidFilter は status または kind が Operation の契約にない値だったことを示す。
var ErrInvalidFilter = errors.New("operation filter has an unknown status or kind")

// OperationFilter は貸し手向けの一覧を絞る。空の項目は絞り込まない。
type OperationFilter struct {
	LendingID string
	Status    string
	Kind      string
}

// AdminStore は借り手と Worker のすべての Operation を読む。絞り込みは返した後にユースケースが行う。
type AdminStore interface {
	ListAllOperations(ctx context.Context, filter OperationFilter) ([]OperationView, error)
}

// AdminQueries は貸し手向けに、すべての借り手と Worker の Operation を読むユースケース。
type AdminQueries struct {
	store  AdminStore
	access authorization.Lenders
	clock  clock.Clock
	audit  appaudit.Logger
}

// NewAdminQueries は保存先、貸し手の確認、時計、監査の記録先を受け取る。
func NewAdminQueries(
	store AdminStore,
	access authorization.Lenders,
	current clock.Clock,
	audit appaudit.Logger,
) *AdminQueries {
	return &AdminQueries{store: store, access: access, clock: current, audit: audit}
}

// List は貸し手に、条件に合う Operation を新しい順に返す。Worker が作った依頼者のない
// Operation（RequestedBy が空）も含める。貸し手以外は 403。
func (q *AdminQueries) List(
	ctx context.Context,
	caller appactor.Principal,
	filter OperationFilter,
) ([]OperationView, error) {
	err := authorization.RequireLender(ctx, q.access, q.clock, q.audit, caller, "operations")
	if err != nil {
		return nil, err
	}

	if (filter.Status != "" && !domain.Status(filter.Status).Valid()) ||
		(filter.Kind != "" && !domain.Kind(filter.Kind).Valid()) {
		return nil, ErrInvalidFilter
	}

	records, err := q.store.ListAllOperations(ctx, filter)
	if err != nil {
		return nil, err
	}

	items := make([]OperationView, 0, len(records))

	for index := range records {
		record := records[index]
		if !filter.matches(&record) {
			continue
		}

		err = prepareView(&record)
		if err != nil {
			return nil, err
		}

		items = append(items, record)
	}

	sortNewestFirst(items)

	return items, nil
}

func (f OperationFilter) matches(view *OperationView) bool {
	return (f.LendingID == "" || view.LendingID == f.LendingID) &&
		(f.Status == "" || view.Status == f.Status) &&
		(f.Kind == "" || view.Kind == f.Kind)
}
