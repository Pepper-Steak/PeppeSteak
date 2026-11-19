package lending

import (
	"context"
	"strings"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// Create は貸出だけを作る。外部操作がないため Operation は作らない。
func (s *Service) Create(
	ctx context.Context,
	caller identity.Principal,
	command CreateCommand,
) (View, error) {
	var result View
	var reference identity.BorrowerReference

	prepare := func() error {
		var err error

		reference, err = s.resolveBorrower(ctx, command.BorrowerID)

		return err
	}

	err := s.transactPrepared(ctx, caller, "owner", prepare, func(tx Transaction) error {
		lending, err := s.newLending(command, reference)
		if err != nil {
			return err
		}

		lendings, err := tx.List(ctx)
		if err != nil {
			return err
		}

		for _, existing := range lendings {
			if existing.Borrower() == lending.Borrower() && existing.Status() != domain.Terminated {
				return domain.ErrDuplicate
			}
		}

		err = tx.Add(ctx, lending)
		if err != nil {
			return err
		}

		result = lendingView(lending, domain.Resources{})

		return nil
	})
	if err != nil {
		return View{}, toError(err)
	}

	s.record(ctx, caller, "lending.create", result.ID, "success", "")

	return result, nil
}

func (s *Service) resolveBorrower(
	ctx context.Context,
	id string,
) (identity.BorrowerReference, error) {
	if strings.TrimSpace(id) == "" {
		return identity.BorrowerReference{}, apperror.Invalid(
			"borrowerId",
			"lending.invalid_borrower",
			"borrowerId is required",
		)
	}

	return s.access.ResolveBorrower(ctx, id)
}

func (s *Service) newLending(
	command CreateCommand,
	reference identity.BorrowerReference,
) (domain.Lending, error) {
	borrower, err := domain.NewBorrower(
		domain.UserID(reference.UserID),
		domain.OrganizationID(reference.OrganizationID),
	)
	if err != nil {
		return domain.Lending{}, err
	}

	limits, err := domain.NewResources(command.Limits.CPUCores, command.Limits.MemoryMiB,
		command.Limits.StorageGiB, command.Limits.InstanceCount, command.Limits.PublicNameCount)
	if err != nil {
		return domain.Lending{}, err
	}

	return domain.New(s.ids.NewLendingID(), borrower, command.ExpiresAt, limits, s.clock.Now())
}
