package lending

import (
	"context"
	"errors"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/retry"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

const auditReasonNormal = "normal"

// Service は要求ごとの認可とトランザクションを管理する。
type Service struct {
	store  Store
	access identity.LendingAccess
	clock  Clock
	ids    IDGenerator
	audit  appaudit.Logger
}

// NewService は保存・所属照会の port を受け取り、貸出の Service を作る。
func NewService(
	store Store,
	access identity.LendingAccess,
	clock Clock,
	ids IDGenerator,
	audit appaudit.Logger,
) *Service {
	return &Service{store: store, access: access, clock: clock, ids: ids, audit: audit}
}

// GetForBorrower は呼び出し元が操作できる借り手の未終了貸出を返す。期限切れも照会対象になる。
// 本人でも所属の有効な組織でもない借り手は、存在しない場合と同じ NotFound にする。
func (s *Service) GetForBorrower(
	ctx context.Context,
	caller appactor.Principal,
	borrowerID string,
) (View, error) {
	var (
		result    View
		reference appactor.BorrowerReference
	)

	prepare := func() error {
		var err error

		reference, err = s.access.ActingBorrower(ctx, caller.UserID, borrowerID, s.clock.Now())

		return err
	}

	err := s.transactPrepared(ctx, caller, "", prepare, func(tx Transaction) error {
		borrower, err := toBorrower(reference)
		if err != nil {
			return err
		}

		result, err = readBorrowerLending(ctx, tx, borrower)

		return err
	})
	if err != nil {
		return View{}, toError(err)
	}

	return result, nil
}

func readBorrowerLending(
	ctx context.Context,
	tx Transaction,
	borrower domain.Borrower,
) (View, error) {
	lendings, err := tx.List(ctx)
	if err != nil {
		return View{}, err
	}

	for _, lending := range lendings {
		if lending.IsOpenFor(borrower) {
			return readView(ctx, tx, lending)
		}
	}

	return View{}, domain.ErrNotFound
}

// List は貸し手へ終了済みを含む全貸出を返す。
func (s *Service) List(ctx context.Context, caller appactor.Principal) ([]View, error) {
	var result []View

	err := s.transact(ctx, caller, "owner", func(tx Transaction) error {
		lendings, err := tx.List(ctx)
		if err != nil {
			return err
		}

		result = make([]View, 0, len(lendings))
		for _, lending := range lendings {
			view, readErr := readView(ctx, tx, lending)
			if readErr != nil {
				return readErr
			}

			result = append(result, view)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

// Get は貸し手へ指定した貸出を返す。
func (s *Service) Get(ctx context.Context, caller appactor.Principal, id string) (View, error) {
	var result View

	err := s.transact(ctx, caller, "owner", func(tx Transaction) error {
		lending, err := tx.Find(ctx, domain.ID(id))
		if err != nil {
			return err
		}

		result, err = readView(ctx, tx, lending)

		return err
	})
	if err != nil {
		return View{}, err
	}

	return result, nil
}

func readView(ctx context.Context, tx Transaction, lending domain.Lending) (View, error) {
	usage, err := tx.Usage(ctx, lending.ID())
	if err != nil {
		return View{}, err
	}

	return lendingView(lending, usage), nil
}

func (s *Service) transact(
	ctx context.Context,
	caller appactor.Principal,
	requiredRole string,
	fn func(Transaction) error,
) error {
	return s.transactPrepared(ctx, caller, requiredRole, func() error { return nil }, fn)
}

// transactPrepared は各試行で認可と identity の読み取りを終えてから transaction を開始する。
// 単一接続を共有する adapter でも、transaction 内から別の接続を要求しない。
// identity と貸出は同一 snapshot ではない。競合時には identity も読み直す。
func (s *Service) transactPrepared(
	ctx context.Context,
	caller appactor.Principal,
	requiredRole string,
	prepare func() error,
	fn func(Transaction) error,
) error {
	return retry.Run(domain.ErrVersionConflict, func() error {
		err := s.authorize(ctx, caller, requiredRole)
		if err != nil {
			return err
		}

		err = prepare()
		if err != nil {
			return toError(err)
		}

		if s.store == nil {
			return apperror.NotImplemented("lending persistence is unavailable")
		}

		err = s.store.Transact(ctx, fn)
		if errors.Is(err, domain.ErrVersionConflict) {
			return err
		}

		return toError(err)
	})
}

func (s *Service) authorize(
	ctx context.Context,
	caller appactor.Principal,
	requiredRole string,
) error {
	return authorizeCaller(ctx, authorizer{
		access: s.access, clock: s.clock, audit: s.audit, target: "lending",
	}, caller, requiredRole)
}

// authorizer は認可の判定に使う port。拒否した記録の対象名は target に書く。
type authorizer struct {
	access identity.LendingAccess
	clock  Clock
	audit  appaudit.Logger
	target string
}

func authorizeCaller(
	ctx context.Context,
	auth authorizer,
	caller appactor.Principal,
	requiredRole string,
) error {
	if caller.UserID == "" {
		return apperror.Unauthenticated()
	}

	profile, err := auth.access.GetMe(ctx, caller)
	if err != nil {
		return err
	}

	if profile.ID != caller.UserID {
		return apperror.Unauthenticated()
	}

	if requiredRole != "" && profile.Role != requiredRole {
		appaudit.RecordRequestDecision(ctx, auth.audit, auth.clock, caller, appaudit.Decision{
			Action: "authorization.denied",
			Target: auth.target,
			Result: outcome.Denied(),
			Reason: "auth.owner_required",
		})

		return apperror.New(apperror.KindForbidden, "auth.owner_required", "owner role required")
	}

	return nil
}
