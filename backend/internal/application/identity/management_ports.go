package identity

import (
	"context"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// ManagementStore atomically commits the callback or rolls back every write, including commit failures.
// Transactions must serialize authorization, token consumption, global issuer/subject uniqueness,
// and session revocation. Conflicts return domain.ErrVersionConflict; callbacks are not retried by the store.
type ManagementStore interface {
	Transact(ctx context.Context, change func(ManagementTransaction) error) error
}

// ManagementTransaction is the persistent identity contract for Issue #10.
type ManagementTransaction interface {
	// User reads and writes include SSH keys and external identities as one aggregate.
	FindUser(ctx context.Context, id domain.UserID) (domain.User, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	AddUser(ctx context.Context, user domain.User) error
	SaveUser(ctx context.Context, user domain.User) error
	FindInvitation(ctx context.Context, value string) (domain.Invitation, error)
	// New invitations require unique IDs and digests; consumption must not overwrite a concurrent change.
	SaveInvitation(ctx context.Context, invitation domain.Invitation) error
	// RevokeSession checks the verified session reference, never a client-supplied user ID.
	RevokeSession(ctx context.Context, value string) error
	// RevokeUserSessions removes all sessions, including those authenticated through other links.
	RevokeUserSessions(ctx context.Context, id domain.UserID) error
}

// InvitationSecrets generates CSPRNG tokens with at least 160 bits of entropy and opaque IDs.
// Digest must return a deterministic cryptographic hash, never the raw token.
type InvitationSecrets interface {
	NewID() string
	NewToken() (string, error)
	Digest(token string) string
}

// AuthenticatedSession is supplied only by a server-side session verifier.
// UserID may be empty for an IdP-authenticated visitor accepting their first invitation.
type AuthenticatedSession struct {
	Reference   string
	UserID      string
	Issuer      string
	Subject     string
	DisplayName string
}

// VerifiedSessionAuthenticator supports both registered users and invitation recipients.
// It validates expiry and returns an opaque revocable session reference, not cookie secrets.
type VerifiedSessionAuthenticator interface {
	VerifySession(ctx context.Context, value string) (AuthenticatedSession, error)
}

type authenticatedSessionKey struct{}

// WithAuthenticatedSession is called only after successful server-side verification.
func WithAuthenticatedSession(ctx context.Context, session AuthenticatedSession) context.Context {
	return context.WithValue(ctx, authenticatedSessionKey{}, session)
}

// AuthenticatedSessionFromContext returns verified authentication evidence.
func AuthenticatedSessionFromContext(ctx context.Context) (AuthenticatedSession, bool) {
	session, ok := ctx.Value(authenticatedSessionKey{}).(AuthenticatedSession)

	return session, ok && session.Reference != ""
}

// ExternalIdentityView deliberately excludes the provider subject.
type ExternalIdentityView struct {
	ID          string
	Issuer      string
	DisplayName string
	LinkedAt    time.Time
}

// UserView is the management representation of a user.
type UserView struct {
	ID                 string
	DisplayName        string
	Role               string
	ExternalIdentities []ExternalIdentityView
}

// InvitationView contains the raw token only in the issuance response.
type InvitationView struct {
	Token     string
	ExpiresAt time.Time
}
