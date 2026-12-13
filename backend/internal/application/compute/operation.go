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

func applyPowerState(
	state *domain.Snapshot,
	target domain.PowerTarget,
	operationID string,
) error {
	instance := domain.Restore(state)
	err := instance.ChangePowerState(target, operationID)
	*state = instance.Snapshot()

	return err
}

func deleteInstance(
	tx Tx,
	state *domain.Snapshot,
	operationID string,
	now time.Time,
) error {
	instance := domain.Restore(state)
	if (state.Lifecycle != domain.LifecycleCreating &&
		state.Lifecycle != domain.LifecycleAwaitingFirstBoot) ||
		state.ActiveOperationID == "" {
		err := instance.RequestDeletion(operationID)
		*state = instance.Snapshot()

		return err
	}

	creation, found, err := tx.Operation(state.ActiveOperationID)
	if err != nil {
		return err
	}

	if !found || creation.Kind != Create || creation.TargetType != operationTargetInstance ||
		creation.TargetID != state.ID {
		return domain.ErrState
	}

	err = instance.DeleteAfterInterruptedCreation(creation.ID, creation.Status, operationID)
	if err != nil {
		return err
	}

	err = tx.CancelCreation(creation.ID, now)
	*state = instance.Snapshot()

	return err
}

// FindOperation returns authorized VM progress or found=false when the connected store has no such ID.
func (s *Service) FindOperation(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) (processmanager.OperationView, bool, error) {
	var view processmanager.OperationView
	if s == nil || s.store == nil {
		return view, false, apperror.NotImplemented("VM operation store is unavailable")
	}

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
