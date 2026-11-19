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

	err := s.authorize(ctx, caller, "owner")
	if err != nil {
		return View{}, err
	}

	lending, err := s.newLending(ctx, command)
	if err != nil {
		return View{}, toError(err)
	}

	err = s.transact(ctx, caller, "owner", func(tx Transaction) error {
		lendings, listErr := tx.List(ctx)
		if listErr != nil {
			return listErr
		}

		for _, existing := range lendings {
			if existing.Borrower() == lending.Borrower() && existing.Status() != domain.Terminated {
				return domain.ErrDuplicate
			}
		}

		addErr := tx.Add(ctx, lending)
		if addErr != nil {
			return addErr
		}

		result = lendingView(lending, domain.Resources{})

		return nil
	})
	if err != nil {
		return View{}, err
	}

	s.record(ctx, caller, "lending.create", result.ID, "success", "")

	return result, nil
}

func (s *Service) newLending(ctx context.Context, command CreateCommand) (domain.Lending, error) {
	if strings.TrimSpace(command.BorrowerID) == "" {
		return domain.Lending{}, apperror.Invalid(
			"borrowerId",
			"lending.invalid_borrower",
			"borrowerId is required",
		)
	}

	reference, err := s.access.ResolveBorrower(ctx, command.BorrowerID)
	if err != nil {
		return domain.Lending{}, err
	}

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
