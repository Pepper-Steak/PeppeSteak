// Package authorization は、どのコンテキストも使う「貸し手か」の確認を定義する。
// 役割の正本は identity にあり、identity が Lenders を実装する。他のコンテキストは、
// identity の画面向けの DTO（MeView）に依存せず、この狭い契約だけを使う。
// コンテキストに属さないので apperror・retry と同じ位置に置く。
package authorization

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

// Lenders は呼び出し元が貸し手かを、保存された利用者から確かめる port。
type Lenders interface {
	// IsLender はセッションの役割を信用せず、保存された役割で判定する。
	// 存在しない利用者や、セッションと保存の ID の食い違いには apperror.Unauthenticated を返す。
	IsLender(ctx context.Context, caller actor.Principal) (bool, error)
}

// RequireLender は貸し手でない呼び出し元を 403 にし、拒否を監査に記録する。
func RequireLender(
	ctx context.Context,
	lenders Lenders,
	current clock.Clock,
	logger audit.Logger,
	caller actor.Principal,
	target string,
) error {
	lender, err := lenders.IsLender(ctx, caller)
	if err != nil {
		return err
	}

	if lender {
		return nil
	}

	audit.RecordRequestDecision(ctx, logger, current, caller, audit.Decision{
		Action: "authorization.denied",
		Target: target,
		Result: outcome.Denied(),
		Reason: apperror.CodeAuthOwnerRequired,
	})

	return apperror.New(
		apperror.KindForbidden,
		apperror.CodeAuthOwnerRequired,
		"owner role required",
	)
}
