package lending

import (
	"context"
	"strings"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// Create は貸出だけを作る。外部操作がないため Operation は作らない。
func (s *Service) Create(
	ctx context.Context,
	caller identity.Principal,
	command CreateCommand,
) (View, error) {
	var (
		result    View
		reference identity.BorrowerReference
	)

	verifyBorrowerBeforeTransaction := func() error {
		var err error

		reference, err = s.verifyBorrower(ctx, command.Borrower)

		return err
	}

	err := s.transactPrepared(
		ctx,
		caller,
		"owner",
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

	identity.RecordRequestDecision(ctx, s.audit, s.clock, caller, identity.AuditDecision{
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
	reference identity.BorrowerReference,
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
) (identity.BorrowerReference, error) {
	reference, err := borrowerReference(borrower)
	if err != nil {
		return identity.BorrowerReference{}, err
	}

	err = s.access.VerifyBorrower(ctx, reference)
	if err != nil {
		return identity.BorrowerReference{}, err
	}

	return reference, nil
}

func borrowerReference(borrower BorrowerData) (identity.BorrowerReference, error) {
	if strings.TrimSpace(borrower.ID) == "" {
		return identity.BorrowerReference{}, invalidBorrower(
			"borrower.id",
			"borrower.id is required",
		)
	}

	switch borrower.Kind {
	case identity.BorrowerKindUser:
		return identity.BorrowerReference{UserID: borrower.ID, OrganizationID: ""}, nil
	case identity.BorrowerKindOrganization:
		return identity.BorrowerReference{UserID: "", OrganizationID: borrower.ID}, nil
	default:
		return identity.BorrowerReference{}, invalidBorrower(
			"borrower.kind",
			"borrower.kind must be user or organization",
		)
	}
}

func toBorrower(reference identity.BorrowerReference) (domain.Borrower, error) {
	return domain.NewBorrower(
		domain.UserID(reference.UserID),
		domain.OrganizationID(reference.OrganizationID),
	)
}

func (s *Service) newLending(
	command CreateCommand,
	reference identity.BorrowerReference,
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
