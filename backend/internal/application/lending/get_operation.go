package lending

import (
	"context"
	"errors"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// GetOperation は Operation の借り手として操作できる利用者と貸し手に Operation を返す。
// それ以外には、存在しない場合と同じ NotFound を返す。
func (s *Service) GetOperation(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) (processmanager.OperationView, error) {
	view, found, err := s.readAuthorizedOperation(ctx, caller, id)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if !found {
		return processmanager.OperationView{}, toError(ErrOperationNotFound)
	}

	return view, nil
}

// FindOperation reads and authorizes a lending Operation for the compatibility lookup.
func (s *Service) FindOperation(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) (processmanager.OperationView, bool, error) {
	if s == nil || s.store == nil {
		return processmanager.OperationView{}, false, apperror.NotImplemented(
			"lending operation store is unavailable",
		)
	}

	return s.readAuthorizedOperation(ctx, caller, id)
}

func (s *Service) readAuthorizedOperation(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) (processmanager.OperationView, bool, error) {
	var (
		result processmanager.OperationView
		found  bool
	)

	err := s.transact(ctx, caller, noLenderRequirement, func(tx Transaction) error {
		found = false

		record, err := tx.FindOperation(ctx, id)
		if errors.Is(err, ErrOperationNotFound) {
			return nil
		}

		if err != nil {
			return err
		}

		lending, err := tx.Find(ctx, domain.ID(record.TargetID))
		if err != nil {
			return err
		}

		result = operationView(&record, lending)
		found = true

		return nil
	})
	if err != nil || !found {
		return processmanager.OperationView{}, false, err
	}

	err = processmanager.AuthorizeDetail(ctx, s.access, caller, result.Borrower, s.clock.Now())
	if err != nil {
		return processmanager.OperationView{}, true, err
	}

	// The legacy lending table records acceptance but has no saved step progress.
	if result.Status != processmanager.StatusPending {
		return processmanager.OperationView{}, true, apperror.NotImplemented(
			"lending operation progress is unavailable",
		)
	}

	return result, true, nil
}
