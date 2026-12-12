package identity

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
)

// Principal is retained as an alias for identity's public contracts. Shared caller data lives in actor.
type Principal = actor.Principal

// WithPrincipal is retained for existing presentation adapters; new code should use actor.WithPrincipal.
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return actor.WithPrincipal(ctx, principal)
}

// PrincipalFromContext is retained for compatibility; application use cases should accept a caller argument.
func PrincipalFromContext(ctx context.Context) (Principal, error) {
	return actor.PrincipalFromContext(ctx)
}

// SessionAuthenticator resolves a session token to the shared caller contract.
type SessionAuthenticator interface {
	Authenticate(ctx context.Context, token string) (Principal, error)
}
