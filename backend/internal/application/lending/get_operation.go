package lending

import (
	"context"
	"errors"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// GetOperation は Operation の借り手として操作できる利用者と貸し手に Operation を返す。
// それ以外には、存在しない場合と同じ NotFound を返す。
func (s *Service) GetOperation(
	ctx context.Context,
	caller identity.Principal,
	id string,
) (OperationView, error) {
	view, found, err := s.readAuthorizedOperation(ctx, caller, id)
	if err != nil {
		return OperationView{}, err
	}

	if !found {
		return OperationView{}, toError(ErrOperationNotFound)
	}

	return view, nil
}

// FindOperation reads and authorizes a lending Operation for the compatibility lookup.
func (s *Service) FindOperation(
	ctx context.Context,
	id string,
) (processmanager.OperationView, bool, error) {
	caller, err := identity.PrincipalFromContext(ctx)
	if err != nil {
		return OperationView{}, false, err
	}

	if s == nil || s.store == nil {
		return OperationView{}, false, apperror.New(
			apperror.KindUnavailable,
			"api.not_implemented",
			"lending operation store is unavailable",
		)
	}

	return s.readAuthorizedOperation(ctx, caller, id)
}

func (s *Service) readAuthorizedOperation(
	ctx context.Context,
	caller identity.Principal,
	id string,
) (processmanager.OperationView, bool, error) {
	var (
		result OperationView
		found  bool
	)

	err := s.transact(ctx, caller, "", func(tx Transaction) error {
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

		result = operationView(record, lending)
		found = true

		return nil
	})
	if err != nil || !found {
		return OperationView{}, false, err
	}

	err = processmanager.AuthorizeDetail(ctx, s.access, caller, result.Borrower, s.clock.Now())
	if err != nil {
		return OperationView{}, true, err
	}

	// The legacy lending table records acceptance but has no saved step progress.
	if result.Status != operationPending {
		return OperationView{}, true, apperror.New(
			apperror.KindUnavailable,
			"api.not_implemented",
			"lending operation progress is unavailable",
		)
	}

	return result, true, nil
}
