package lending

import (
	"context"
	"strings"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// Create は貸出だけを作る。外部操作がないため Operation は作らない。
func (s *Service) Create(
	ctx context.Context,
	caller appactor.Principal,
	command CreateCommand,
) (View, error) {
	var (
		result    View
		reference appactor.BorrowerReference
	)

	verifyBorrowerBeforeTransaction := func() error {
		var err error

		reference, err = s.verifyBorrower(ctx, command.Borrower)

		return err
	}

	err := s.transactPrepared(
		ctx,
		caller,
		lenderRequired,
		verifyBorrowerBeforeTransaction,
		func(tx Transaction) error {
			var txErr error

			result, txErr = s.createInTransaction(ctx, tx, command, reference)

			return txErr
		},
	)
	if err != nil {
		return View{}, err
	}

	appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
		Action: "lending.create",
		Target: result.ID,
		Result: outcome.Success(),
		Reason: auditReasonNormal,
	})

	return result, nil
}

func (s *Service) createInTransaction(
	ctx context.Context,
	tx Transaction,
	command CreateCommand,
	reference appactor.BorrowerReference,
) (View, error) {
	lending, err := s.newLending(command, reference)
	if err != nil {
		return View{}, err
	}

	lendings, err := tx.List(ctx)
	if err != nil {
		return View{}, err
	}

	for _, existing := range lendings {
		if existing.IsOpenFor(lending.Borrower()) {
			return View{}, domain.ErrDuplicate
		}
	}

	err = tx.Add(ctx, lending)
	if err != nil {
		return View{}, err
	}

	return lendingView(lending, domain.Resources{}), nil
}

// verifyBorrower は種別と ID の形を確かめてから、identity に登録・承認を問い合わせる。
func (s *Service) verifyBorrower(
	ctx context.Context,
	borrower BorrowerData,
) (appactor.BorrowerReference, error) {
	reference, err := borrowerReference(borrower)
	if err != nil {
		return appactor.BorrowerReference{}, err
	}

	err = s.access.VerifyBorrower(ctx, reference)
	if err != nil {
		return appactor.BorrowerReference{}, err
	}

	return reference, nil
}

func borrowerReference(borrower BorrowerData) (appactor.BorrowerReference, error) {
	if strings.TrimSpace(borrower.ID) == "" {
		return appactor.BorrowerReference{}, invalidBorrower(
			"borrower.id",
			"borrower.id is required",
		)
	}

	switch borrower.Kind {
	case appactor.BorrowerKindUser:
		return appactor.BorrowerReference{UserID: borrower.ID, OrganizationID: ""}, nil
	case appactor.BorrowerKindOrganization:
		return appactor.BorrowerReference{UserID: "", OrganizationID: borrower.ID}, nil
	default:
		return appactor.BorrowerReference{}, invalidBorrower(
			"borrower.kind",
			"borrower.kind must be user or organization",
		)
	}
}

func toBorrower(reference appactor.BorrowerReference) (domain.Borrower, error) {
	return domain.NewBorrower(
		domain.UserID(reference.UserID),
		domain.OrganizationID(reference.OrganizationID),
	)
}

func (s *Service) newLending(
	command CreateCommand,
	reference appactor.BorrowerReference,
) (domain.Lending, error) {
	borrower, err := toBorrower(reference)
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
