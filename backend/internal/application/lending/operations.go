package lending

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

const ownerRole = "owner"

// GetOperation は Operation の借り手として操作できる利用者と貸し手に Operation を返す。
// それ以外には、存在しない場合と同じ NotFound を返す。
func (s *Service) GetOperation(
	ctx context.Context,
	caller identity.Principal,
	id string,
) (OperationView, error) {
	var result OperationView

	err := s.transact(ctx, caller, "", func(tx Transaction) error {
		record, err := tx.FindOperation(ctx, id)
		if err != nil {
			return err
		}

		lending, err := tx.Find(ctx, domain.ID(record.TargetID))
		if err != nil {
			return err
		}

		result = operationView(record, lending)

		return nil
	})
	if err != nil {
		return OperationView{}, err
	}

	err = s.authorizeBorrower(ctx, caller, result.Borrower)
	if err != nil {
		return OperationView{}, err
	}

	return result, nil
}

// authorizeBorrower は貸し手か、借り手として操作できる利用者だけを通す。
// identity の読み取りなので、貸出の transaction の外で呼ぶ。
func (s *Service) authorizeBorrower(
	ctx context.Context,
	caller identity.Principal,
	borrower BorrowerData,
) error {
	profile, err := s.access.GetMe(ctx, caller)
	if err != nil {
		return err
	}

	if profile.Role == ownerRole {
		return nil
	}

	expected, err := borrowerReference(borrower)
	if err != nil {
		return err
	}

	acting, err := s.access.ActingBorrower(ctx, caller.UserID, borrower.ID, s.clock.Now())

	appErr, isAppError := apperror.As(err)
	if isAppError && appErr.Kind == apperror.KindNotFound {
		return toError(ErrOperationNotFound)
	}

	if err != nil {
		return err
	}

	if acting != expected {
		return toError(ErrOperationNotFound)
	}

	return nil
}
