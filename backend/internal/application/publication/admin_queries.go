package publication

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/authorization"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

// LendingEndpointReader は貸出の存在を確認し、保存された貸出 ID が一致する公開サービスを読む。
// 貸出や公開サービスの状態で絞り込まない。貸出が存在しなければ NotFound を返し、
// 貸出は存在するが公開サービスがなければエラーなしの空の結果を返す。
type LendingEndpointReader interface {
	ListLendingEndpoints(ctx context.Context, lendingID string) ([]domain.Endpoint, error)
}

// AdminEndpointQueries は貸し手向けの公開サービス照会を扱う。
type AdminEndpointQueries struct {
	reader LendingEndpointReader
	access authorization.Lenders
	clock  clock.Clock
	audit  audit.Logger
}

// NewAdminEndpointQueries は読み取り先、貸し手の確認、時計、監査の記録先を受け取る。
func NewAdminEndpointQueries(
	reader LendingEndpointReader,
	access authorization.Lenders,
	current clock.Clock,
	logger audit.Logger,
) *AdminEndpointQueries {
	return &AdminEndpointQueries{reader: reader, access: access, clock: current, audit: logger}
}

// ListByLending は貸し手の認可後に、指定された貸出に属する公開サービスを返す。
func (q *AdminEndpointQueries) ListByLending(
	ctx context.Context,
	caller actor.Principal,
	lendingID string,
) ([]EndpointView, error) {
	err := authorization.RequireLender(ctx, q.access, q.clock, q.audit, caller, "endpoint")
	if err != nil {
		return nil, err
	}

	endpoints, err := q.reader.ListLendingEndpoints(ctx, lendingID)
	if err != nil {
		problem, ok := apperror.As(err)
		if ok && problem.Kind == apperror.KindNotFound {
			return nil, apperror.NotFound(apperror.CodeLendingNotFound)
		}

		return nil, err
	}

	return endpointViews(endpoints), nil
}
