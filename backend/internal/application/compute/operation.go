package compute

import (
	"context"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

const operationTargetInstance = "instance"

func applyToInstance(
	tx Tx,
	state *domain.Snapshot,
	cmd Command,
	id string,
	now time.Time,
) (domain.Snapshot, error) {
	instance := domain.Restore(state)
	if cmd.Action != Delete || (state.Lifecycle != domain.LifecycleCreating &&
		state.Lifecycle != domain.LifecycleAwaitingFirstBoot) ||
		state.ActiveOperationID == "" {
		err := instance.Apply(cmd.Action, id, cmd.LookupEnabled)

		return instance.Snapshot(), err
	}

	creation, found, err := tx.Operation(state.ActiveOperationID)
	if err != nil {
		return *state, err
	}

	if !found || creation.Kind != Create || creation.TargetType != operationTargetInstance ||
		creation.TargetID != state.ID {
		return *state, domain.ErrState
	}

	err = instance.DeleteAfterInterruptedCreation(creation.ID, creation.Status, id)
	if err != nil {
		return *state, err
	}

	err = tx.CancelCreation(creation.ID, now)

	return instance.Snapshot(), err
}

// FindOperation returns authorized VM progress or found=false when the connected store has no such ID.
func (s *Service) FindOperation(
	ctx context.Context,
	id string,
) (processmanager.OperationView, bool, error) {
	var view processmanager.OperationView
	if s == nil || s.store == nil {
		return view, false, apperror.New(
			apperror.KindUnavailable, "api.not_implemented", "VM operation store is unavailable",
		)
	}

	caller, err := identity.PrincipalFromContext(ctx)
	if err != nil {
		return view, false, err
	}

	var found bool

	err = s.store.Transact(ctx, func(tx Tx) error {
		var readErr error

		view, found, readErr = tx.Operation(id)
		if readErr != nil || !found {
			return readErr
		}

		owner, readErr := tx.IsOwner(caller.UserID)
		if readErr != nil || owner {
			return readErr
		}

		scope, readErr := tx.Scope(view.Borrower.ID, s.now())
		if readErr != nil {
			return readErr
		}

		if scope.Borrower == view.Borrower && scope.permits(caller.UserID) {
			return nil
		}

		return apperror.NotFound("operation.not_found")
	})

	return view, found, err
}
