package lending

import (
	"context"
	"errors"
	"strings"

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

	// 競合時は認可と借り手の確認からやり直す。identity への読み取りは
	// 貸出のトランザクションより前に行い、同じ DB 接続の再取得を避ける。
	for range maxSaveAttempts {
		err := s.authorize(ctx, caller, "owner")
		if err != nil {
			return View{}, err
		}

		reference, err := s.verifyBorrower(ctx, command.Borrower)
		if err != nil {
			return View{}, toError(err)
		}

		err = s.store.Transact(ctx, func(tx Transaction) error {
			var txErr error

			result, txErr = s.createInTransaction(ctx, tx, command, reference)

			return txErr
		})
		if errors.Is(err, domain.ErrVersionConflict) {
			continue
		}

		if err != nil {
			return View{}, toError(err)
		}

		s.record(ctx, caller, "lending.create", result.ID, "success", "")

		return result, nil
	}

	return View{}, toError(domain.ErrVersionConflict)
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
		if existing.Borrower() == lending.Borrower() && existing.Status() != domain.Terminated {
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
