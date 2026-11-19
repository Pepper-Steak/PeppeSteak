package lending

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
)

// GetOperation returns an operation created by the current caller.
func (s *Service) GetOperation(
	ctx context.Context,
	caller identity.Principal,
	id string,
) (OperationView, error) {
	var result OperationView

	err := s.transact(ctx, caller, "", func(tx Transaction) error {
		var findErr error

		result, findErr = tx.FindOperation(ctx, caller.UserID, id)

		return findErr
	})
	if err != nil {
		return OperationView{}, err
	}

	return result, nil
}
