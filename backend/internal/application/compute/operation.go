package compute

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

const operationTargetInstance = "instance"

// deleteInstance は削除を受け付ける。作成が終わっていなければ、止まった作成を取り消して置き換える。
// どちらで受け付けるかは集約が決め、ここでは作成の Operation の読み取りと取り消しだけを行う。
func deleteInstance(
	tx Tx,
	instance *domain.Instance,
	operationID string,
	now time.Time,
) error {
	creationID, creating := instance.ActiveCreation()
	if !creating {
		return instance.RequestDeletion(operationID)
	}

	creation, found, err := tx.Operation(creationID)
	if err != nil {
		return err
	}

	if !found || creation.Kind != Create || creation.TargetType != operationTargetInstance ||
		creation.TargetID != instance.ID() {
		return domain.ErrState
	}

	err = instance.DeleteAfterInterruptedCreation(creation.ID, creation.Status, operationID)
	if err != nil {
		return err
	}

	return tx.CancelCreation(creation.ID, now)
}

// FindOperation returns authorized VM progress or found=false when the connected store has no such ID.
func (s *Service) FindOperation(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) (processmanager.OperationView, bool, error) {
	var view processmanager.OperationView

	var found bool

	err := s.store.Transact(ctx, func(tx Tx) error {
		var readErr error

		view, found, readErr = tx.Operation(id)
		if readErr != nil || !found {
			return readErr
		}

		owner, readErr := tx.IsOwner(caller.UserID)
		if readErr != nil || owner {
			return readErr
		}

		scope, readErr := tx.Scope(view.Borrower.ID, s.clock.Now())
		if readErr != nil {
			return readErr
		}

		if scope.Borrower == view.Borrower && scope.permits(caller.UserID) {
			return nil
		}

		return apperror.NotFound(apperror.CodeOperationNotFound)
	})

	return view, found, err
}
