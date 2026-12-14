package compute

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

// deleteInstance は削除を受け付ける。作成が終わっていなければ、止まった作成を取り消して置き換える。
// どちらで受け付けるかは集約が決め、ここでは作成の Operation の読み取りと取り消しだけを行う。
func deleteInstance(
	ctx context.Context,
	tx Tx,
	instance *domain.Instance,
	operationID string,
	now time.Time,
) error {
	creationID, creating := instance.ActiveCreation()
	if !creating {
		return instance.RequestDeletion(operationID)
	}

	creation, found, err := tx.Operation(ctx, creationID)
	if err != nil {
		return err
	}

	if !found || creation.Kind != Create || creation.TargetType != processmanager.TargetInstance ||
		creation.TargetID != instance.ID() {
		return domain.ErrState
	}

	err = instance.DeleteAfterInterruptedCreation(creation.ID, creation.Status, operationID)
	if err != nil {
		return err
	}

	return tx.CancelCreation(ctx, creation.ID, now)
}

// Operations は VM の Operation の詳細を、貸し手か対象の借り手として操作できる呼び出し元にだけ返す。
type Operations struct {
	store  Store
	access processmanager.Access
	clock  clock.Clock
}

// NewOperations は Operation の詳細の読み取りを組み立てる。
func NewOperations(store Store, access processmanager.Access, current clock.Clock) *Operations {
	return &Operations{store: store, access: access, clock: current}
}

// FindOperation は見せてよい Operation を返す。ID がなければ found=false を返し、認可はしない。
func (o *Operations) FindOperation(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) (processmanager.OperationView, bool, error) {
	var view processmanager.OperationView

	var found bool

	err := o.store.Transact(ctx, func(tx Tx) error {
		var readErr error

		view, found, readErr = tx.Operation(ctx, id)

		return readErr
	})
	if err != nil || !found {
		return processmanager.OperationView{}, false, err
	}

	err = processmanager.AuthorizeDetail(ctx, o.access, caller, view.Borrower, o.clock.Now())
	if err != nil {
		return processmanager.OperationView{}, false, err
	}

	return view, true, nil
}
