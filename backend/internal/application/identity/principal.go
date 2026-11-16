package identity

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

// Principal はログイン中の呼び出し元を表す。各ユースケースはここから UserID を受け取り、
// リクエスト本文の利用者 ID は使わない。これにより、自分のデータだけを操作できる。
type Principal struct {
	UserID string
	Role   string
}

type principalKey struct{}

// WithPrincipal は呼び出し元を ctx に保存する。presentation の middleware がログイン後に呼ぶ。
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// PrincipalFromContext は呼び出し元を返す。取得できなければ未認証エラーを返す。
func PrincipalFromContext(ctx context.Context) (Principal, error) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	if !ok || principal.UserID == "" {
		return Principal{UserID: "", Role: ""}, apperror.Unauthenticated()
	}

	return principal, nil
}

// SessionAuthenticator はセッショントークンから Principal を取得する。
// 本番用の実装は IdP の決定後（Q-01）に追加する。それまでは
// infrastructure/identity/devauth が開発用の実装を提供する。
type SessionAuthenticator interface {
	// Authenticate はトークンが不明または期限切れなら apperror.Unauthenticated を返す。
	Authenticate(ctx context.Context, token string) (Principal, error)
}
