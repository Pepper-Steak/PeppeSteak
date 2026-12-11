package processmanager

import (
	"cmp"
	"context"
	"errors"
	"slices"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/processmanager"
)

var errInvalidProgress = errors.New("operation has invalid stored progress")

// Queries serves Operation lists and details from a shared store.
type Queries struct {
	store  Store
	access Access
	clock  clock.Clock
	legacy []DetailReader
}

// NewQueries wires the shared read store and identity ports.
func NewQueries(store Store, access Access, current clock.Clock) *Queries {
	return &Queries{store: store, access: access, clock: current, legacy: nil}
}

// NewLegacyQueries preserves existing Location links until Issue #10 supplies a shared store.
// Legacy readers authorize their own records. The primary reader must be connected to conclude
// that a detail is missing. The list requires the shared store.
func NewLegacyQueries(
	access Access,
	current clock.Clock,
	primary DetailReader,
	others ...DetailReader,
) *Queries {
	return &Queries{
		store: nil, access: access, clock: current,
		legacy: append(slices.Clone(others), primary),
	}
}

// List returns only operations of the borrower the caller currently represents.
func (q *Queries) List(ctx context.Context, borrowerID string) ([]OperationView, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if q == nil || q.access == nil {
		return nil, unavailable()
	}

	owner, err := actingBorrower(
		ctx,
		q.access,
		caller.UserID,
		borrowerID,
		q.clock.Now(),
		"borrower.not_found",
	)
	if err != nil {
		return nil, err
	}

	if q.store == nil {
		return nil, unavailable()
	}

	records, err := q.store.ListOperations(ctx, owner)
	if err != nil {
		return nil, err
	}

	items := make([]OperationView, 0, len(records))
	for index := range records {
		record := records[index]
		if record.Borrower != owner {
			continue
		}

		err = prepareView(&record)
		if err != nil {
			return nil, err
		}

		items = append(items, record)
	}

	slices.SortFunc(items, func(left, right OperationView) int {
		if order := right.CreatedAt.Compare(left.CreatedAt); order != 0 {
			return order
		}

		return cmp.Compare(left.ID, right.ID)
	})

	return items, nil
}

// Get authorizes the saved borrower, or the current lender, before returning progress.
func (q *Queries) Get(ctx context.Context, id string) (OperationView, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return OperationView{}, err
	}

	if q == nil {
		return OperationView{}, unavailable()
	}

	if q.store == nil {
		return q.getLegacy(ctx, id)
	}

	view, found, err := q.store.FindOperation(ctx, id)
	if err != nil {
		return OperationView{}, err
	}

	if !found {
		return OperationView{}, apperror.NotFound("operation.not_found")
	}

	err = AuthorizeDetail(ctx, q.access, caller, view.Borrower, q.clock.Now())
	if err != nil {
		return OperationView{}, err
	}

	err = prepareView(&view)

	return view, err
}

func (q *Queries) getLegacy(ctx context.Context, id string) (OperationView, error) {
	for _, reader := range q.legacy {
		if reader == nil {
			return OperationView{}, unavailable()
		}

		view, found, err := reader.FindOperation(ctx, id)
		if err != nil {
			return OperationView{}, err
		}

		if found {
			err = prepareView(&view)

			return view, err
		}
	}

	if len(q.legacy) == 0 {
		return OperationView{}, unavailable()
	}

	return OperationView{}, apperror.NotFound("operation.not_found")
}

func prepareView(view *OperationView) error {
	status := domain.Status(view.Status)
	if !status.Valid() {
		return errInvalidProgress
	}

	if !status.AllowsFailure() {
		view.Failure = nil
	}

	if view.Failure == nil {
		return nil
	}

	if !domain.ValidFailureCode(view.Failure.Code) ||
		!slices.ContainsFunc(view.Steps, func(step OperationStepView) bool {
			return step.Name == view.Failure.Step
		}) {
		return errInvalidProgress
	}

	return nil
}

func unavailable() error {
	return apperror.NotImplemented("operation store is unavailable")
}
