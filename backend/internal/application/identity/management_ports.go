package identity

import (
	"context"
	"errors"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// ErrSessionStoreUnavailable は、セッションを保存する先がまだなく、失効させられないことを示す。
var ErrSessionStoreUnavailable = errors.New("identity: session storage is not connected")

// ManagementStore serializes authorization, token consumption, global issuer/subject uniqueness,
// membership insertion and revocation. All writes roll back on callback or commit failure.
// Conflicts return domain.ErrVersionConflict. Do not retry the callback internally.
type ManagementStore interface {
	Transact(ctx context.Context, fn func(ManagementTransaction) error) error
}

// ManagementTransaction uses the same connection for all operations; never open a second DB connection.
type ManagementTransaction interface {
	UserTransaction
	OrganizationTransaction
}

// UserTransaction reads and writes users, invitations and sessions in a management transaction.
type UserTransaction interface {
	FindUser(ctx context.Context, id domain.UserID) (domain.User, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	AddUser(ctx context.Context, user domain.User) error
	// SaveUser preserves SSH keys and links and enforces global link ID and issuer/subject uniqueness.
	SaveUser(ctx context.Context, user domain.User) error
	// FindUserByExternalIdentity returns domain.ErrUserNotFound when no user owns the pair.
	FindUserByExternalIdentity(ctx context.Context, issuer, subject string) (domain.User, error)
	FindInvitation(ctx context.Context, digest string) (domain.Invitation, error)
	// SaveInvitation enforces unique IDs/digests and prevents concurrent reuse.
	SaveInvitation(ctx context.Context, invitation domain.Invitation) error
	// RevokeSession と RevokeUserSessions は、保存先がなければ ErrSessionStoreUnavailable を返す。
	RevokeSession(ctx context.Context, reference string) error
	RevokeUserSessions(ctx context.Context, userID domain.UserID) error
}

// OrganizationTransaction reads and writes organizations and their invitations.
type OrganizationTransaction interface {
	// FindOrganization returns domain.ErrOrganizationNotFound when the organization does not exist.
	FindOrganization(ctx context.Context, id domain.OrganizationID) (domain.Organization, error)
	ListOrganizations(ctx context.Context) ([]domain.Organization, error)
	ListOrganizationsForUser(ctx context.Context, id domain.UserID) ([]domain.Organization, error)
	HasPendingOrganizationApplication(ctx context.Context, id domain.UserID) (bool, error)
	AddOrganization(ctx context.Context, organization *domain.Organization) error
	// SaveOrganization replaces members, routes and exclusions when the stored version matches.
	SaveOrganization(ctx context.Context, organization *domain.Organization) error
	// DeleteOrganization removes a rejected or withdrawn application and its pending invitations.
	DeleteOrganization(ctx context.Context, id domain.OrganizationID) error
	// UnusedInvitationIDs lists IDs of unconsumed, unexpired organization invitations at now.
	UnusedInvitationIDs(
		ctx context.Context,
		id domain.OrganizationID,
		now time.Time,
	) ([]string, error)
	// DeleteUnusedInvitations invalidates every unconsumed organization invitation (D-80).
	DeleteUnusedInvitations(ctx context.Context, id domain.OrganizationID) error
}

// InvitationSecrets supplies unique IDs (user IDs use a user prefix) and CSPRNG tokens of at least 160 bits.
// Tokens must have at least 32 characters. Digest returns a deterministic cryptographic hash, never plaintext.
type InvitationSecrets interface {
	NewID() string
	// NewOrganizationID returns an identifier that never collides with user IDs (organization prefix).
	NewOrganizationID() string
	NewToken() string
	Digest(token string) string
}

// AuthenticatedSession is server-side authentication evidence. UserID may be empty before first invitation acceptance.
type AuthenticatedSession struct {
	Reference   string
	UserID      string
	Issuer      string
	Subject     string
	DisplayName string
}

// SessionAuthenticator resolves a session token to the shared caller contract.
type SessionAuthenticator interface {
	Authenticate(ctx context.Context, token string) (appactor.Principal, error)
}

// VerifiedSessionAuthenticator verifies lifetime/revocation and resolves the provider identity from session storage.
// No external IdP requests are made in the application transaction.
type VerifiedSessionAuthenticator interface {
	VerifySession(ctx context.Context, token string) (AuthenticatedSession, error)
}
type authenticatedSessionKey struct{}

// WithAuthenticatedSession is called by middleware only after session verification.
func WithAuthenticatedSession(ctx context.Context, session AuthenticatedSession) context.Context {
	return context.WithValue(ctx, authenticatedSessionKey{}, session)
}

// AuthenticatedSessionFromContext reads trusted evidence, not request body fields.
func AuthenticatedSessionFromContext(ctx context.Context) (AuthenticatedSession, bool) {
	session, ok := ctx.Value(authenticatedSessionKey{}).(AuthenticatedSession)

	return session, ok && session.Reference != ""
}

// ExternalIdentityView excludes the private provider subject.
type ExternalIdentityView struct {
	ID          string
	Issuer      string
	DisplayName string
	LinkedAt    time.Time
}

// UserView describes a registered user and public link metadata.
type UserView struct {
	ID                 string
	DisplayName        string
	Role               string
	ExternalIdentities []ExternalIdentityView
}

// InvitationView exposes the raw token only on issuance.
type InvitationView struct {
	Token     string
	ExpiresAt time.Time
}
