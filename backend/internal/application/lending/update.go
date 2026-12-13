package lending

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// Update は貸出の期限・上限を同期で変更する。外部操作がないため Operation は作らない。
// 指定された項目だけを変更し、変更の成功は貸し手の操作として監査へ記録する。
func (s *Service) Update(
	ctx context.Context,
	caller appactor.Principal,
	id string,
	command UpdateCommand,
) (View, error) {
	var result View

	err := s.transact(ctx, caller, lenderRequired, func(tx Transaction) error {
		var txErr error

		result, txErr = s.updateInTransaction(ctx, tx, id, command)

		return txErr
	})
	if err != nil {
		return View{}, err
	}

	appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
		Action: "lending.update",
		Target: id,
		Result: outcome.Success(),
		Reason: auditReasonNormal,
	})

	return result, nil
}

func (s *Service) updateInTransaction(
	ctx context.Context,
	tx Transaction,
	id string,
	command UpdateCommand,
) (View, error) {
	if command.ExpiresAt == nil && command.Limits == nil {
		return View{}, apperror.Invalid(
			"body",
			"lending.no_changes",
			"specify expiresAt or limits",
		)
	}

	lending, err := tx.Find(ctx, domain.ID(id))
	if err != nil {
		return View{}, err
	}

	usage, err := tx.Usage(ctx, lending.ID())
	if err != nil {
		return View{}, err
	}

	changed, err := s.applyUpdate(lending, usage, command)
	if err != nil {
		return View{}, err
	}

	err = tx.Save(ctx, changed)
	if err != nil {
		return View{}, err
	}

	return lendingView(changed, usage), nil
}

func (s *Service) applyUpdate(
	lending domain.Lending,
	usage domain.Resources,
	command UpdateCommand,
) (domain.Lending, error) {
	var err error

	if command.ExpiresAt != nil {
		lending, err = lending.ChangeExpiry(*command.ExpiresAt, s.clock.Now())
		if err != nil {
			return domain.Lending{}, err
		}
	}

	if command.Limits != nil {
		limits, limitsErr := domain.NewResources(
			command.Limits.CPUCores,
			command.Limits.MemoryMiB,
			command.Limits.StorageGiB,
			command.Limits.InstanceCount,
			command.Limits.PublicNameCount,
		)
		if limitsErr != nil {
			return domain.Lending{}, limitsErr
		}

		lending, err = lending.ChangeLimits(limits, usage)
		if err != nil {
			return domain.Lending{}, err
		}
	}

	return lending, nil
}
