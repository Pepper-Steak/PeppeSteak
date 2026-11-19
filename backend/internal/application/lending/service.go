package lending

import (
	"context"
	"errors"
	"slices"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

const maxSaveAttempts = 3

// Service は要求ごとの認可とトランザクションを管理する。
type Service struct {
	store  Store
	access identity.LendingAccess
	clock  Clock
	ids    IDGenerator
	audit  identity.AuditLogger
}

// NewService は保存・所属照会の port を受け取り、貸出の Service を作る。
func NewService(
	store Store,
	access identity.LendingAccess,
	clock Clock,
	ids IDGenerator,
	audit identity.AuditLogger,
) *Service {
	return &Service{store: store, access: access, clock: clock, ids: ids, audit: audit}
}

// GetMine は本人と有効な所属組織の未終了貸出を返す。期限切れも照会対象になる。
func (s *Service) GetMine(ctx context.Context, caller identity.Principal) (View, error) {
	var result View
	var organizations []string

	prepare := func() error {
		var err error

		organizations, err = s.access.ActiveOrganizationIDs(ctx, caller.UserID, s.clock.Now())

		return err
	}

	err := s.transactPrepared(ctx, caller, "", prepare, func(tx Transaction) error {
		lendings, err := tx.List(ctx)
		if err != nil {
			return err
		}

		matches := accessibleLendings(lendings, caller.UserID, organizations)

		switch len(matches) {
		case 0:
			return domain.ErrNotFound
		case 1:
			result, err = readView(ctx, tx, matches[0])

			return err
		default:
			return apperror.New(
				apperror.KindConflict,
				"lending.multiple_matches",
				"more than one unfinished lending is accessible",
			)
		}
	})
	if err != nil {
		return View{}, toError(err)
	}

	return result, nil
}

// List は貸し手へ終了済みを含む全貸出を返す。
func (s *Service) List(ctx context.Context, caller identity.Principal) ([]View, error) {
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
func (s *Service) Get(ctx context.Context, caller identity.Principal, id string) (View, error) {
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
	caller identity.Principal,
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
	caller identity.Principal,
	requiredRole string,
	prepare func() error,
	fn func(Transaction) error,
) error {
	for range maxSaveAttempts {
		err := s.authorize(ctx, caller, requiredRole)
		if err != nil {
			return err
		}

		err = prepare()
		if err != nil {
			return toError(err)
		}

		err = s.store.Transact(ctx, fn)
		if errors.Is(err, domain.ErrVersionConflict) {
			continue
		}

		return toError(err)
	}

	return toError(domain.ErrVersionConflict)
}

func (s *Service) authorize(
	ctx context.Context,
	caller identity.Principal,
	requiredRole string,
) error {
	if caller.UserID == "" {
		return apperror.Unauthenticated()
	}

	profile, err := s.access.GetMe(ctx, caller)
	if err != nil {
		return err
	}

	if profile.ID != caller.UserID {
		return apperror.Unauthenticated()
	}

	if requiredRole != "" && profile.Role != requiredRole {
		s.record(ctx, caller, "authorization.denied", "lending", "denied", "auth.owner_required")

		return apperror.New(apperror.KindForbidden, "auth.owner_required", "owner role required")
	}

	return nil
}

func accessibleLendings(
	lendings []domain.Lending,
	userID string,
	organizations []string,
) []domain.Lending {
	matches := make([]domain.Lending, 0)

	for _, lending := range lendings {
		borrower := lending.Borrower()
		own := borrower.UserID() != "" && string(borrower.UserID()) == userID

		member := borrower.OrganizationID() != "" &&
			slices.Contains(organizations, string(borrower.OrganizationID()))
		if lending.Status() != domain.Terminated && (own || member) {
			matches = append(matches, lending)
		}
	}

	return matches
}

func (s *Service) record(
	ctx context.Context,
	caller identity.Principal,
	action, target, result, reason string,
) {
	if s.audit == nil {
		return
	}

	if reason == "" {
		reason = "normal"
	}

	metadata := identity.AuditMetadataFromContext(ctx)
	event := identity.AuditEvent{
		OccurredAt: s.clock.Now().UTC(), RequestID: metadata.RequestID, ActorID: caller.UserID,
		SourceIP: metadata.SourceIP, Method: metadata.Method,
		Action: action, Target: target, Result: result, Reason: reason,
	}
	s.audit.Record(ctx, &event)
}
