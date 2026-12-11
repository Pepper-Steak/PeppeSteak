package compute

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

const roleOwner = "owner"

// LendingInstanceReader は貸出ごとの VM の台帳を読む。
// 終了した貸出に残った VM も返す（削除が確認されるまで台帳に残る。D-46）。
// 貸出が存在しないときは NotFound を返す。
type LendingInstanceReader interface {
	ListLendingInstances(ctx context.Context, lendingID string) ([]InstanceView, error)
}

// LenderAccess は呼び出し元が貸し手かどうかを、保存された利用者の情報から確かめる。
type LenderAccess interface {
	GetMe(ctx context.Context, caller appactor.Principal) (identity.MeView, error)
}

// AdminInstanceQueries は貸し手向けに、貸出に属する VM を読むユースケース。
type AdminInstanceQueries struct {
	reader LendingInstanceReader
	access LenderAccess
	clock  identity.Clock
	audit  appaudit.Logger
}

// NewAdminInstanceQueries は台帳、貸し手の確認、時計、監査の記録先を受け取る。
func NewAdminInstanceQueries(
	reader LendingInstanceReader,
	access LenderAccess,
	clock identity.Clock,
	audit appaudit.Logger,
) *AdminInstanceQueries {
	return &AdminInstanceQueries{reader: reader, access: access, clock: clock, audit: audit}
}

// ListByLending は貸出の VM をすべて返す。貸し手以外は 403、貸出がなければ 404。
func (q *AdminInstanceQueries) ListByLending(
	ctx context.Context,
	lendingID string,
) ([]InstanceView, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if q.reader == nil {
		return nil, inventoryUnavailable()
	}

	profile, err := q.access.GetMe(ctx, caller)
	if err != nil {
		return nil, err
	}

	if profile.ID != caller.UserID {
		return nil, apperror.Unauthenticated()
	}

	if profile.Role != roleOwner {
		appaudit.RecordRequestDecision(ctx, q.audit, q.clock, caller, appaudit.Decision{
			Action: "authorization.denied",
			Target: "instance",
			Result: outcome.Denied(),
			Reason: "auth.owner_required",
		})

		return nil, apperror.New(
			apperror.KindForbidden,
			"auth.owner_required",
			"owner role required",
		)
	}

	views, err := q.reader.ListLendingInstances(ctx, lendingID)
	if isNotFound(err) {
		return nil, apperror.NotFound("lending.not_found")
	}

	return views, err
}
