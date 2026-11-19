package identity

import (
	"errors"
	"time"
)

const invitationLifetime = 72 * time.Hour

// InvitationID identifies an invitation independently of its secret token.
type InvitationID string

// Invitation errors distinguish missing, expired and conflicting records.
var (
	ErrInvitationNotFound       = errors.New("identity: invitation not found")
	ErrInvitationGone           = errors.New("identity: invitation expired or consumed")
	ErrInvalidInvitation        = errors.New("identity: invalid invitation")
	ErrExternalIdentityConflict = errors.New("identity: external identity already linked")
	ErrExternalIdentityNotFound = errors.New("identity: external identity not found")
	ErrInvalidExternalIdentity  = errors.New("identity: invalid external identity")
)

// Invitation holds only a token digest; the raw token is never persisted.
type Invitation struct {
	id        InvitationID
	userID    UserID
	digest    string
	expiresAt time.Time
	consumed  bool
}

// NewInvitation fixes the target and a 72-hour validity period.
func NewInvitation(
	id InvitationID,
	userID UserID,
	digest string,
	now time.Time,
) (Invitation, error) {
	if id == "" || userID == "" || digest == "" || now.IsZero() {
		return Invitation{}, ErrInvalidInvitation
	}

	return Invitation{
		id:        id,
		userID:    userID,
		digest:    digest,
		expiresAt: now.UTC().Add(invitationLifetime),
		consumed:  false,
	}, nil
}

// ID returns the persistence identifier.
func (i Invitation) ID() InvitationID { return i.id }

// UserID returns the fixed recipient.
func (i Invitation) UserID() UserID { return i.userID }

// Digest returns the token digest.
func (i Invitation) Digest() string { return i.digest }

// ExpiresAt returns the exclusive expiry boundary.
func (i Invitation) ExpiresAt() time.Time { return i.expiresAt }

// Consumed reports whether the invitation has already been used.
func (i Invitation) Consumed() bool { return i.consumed }

// RestoreInvitation reconstructs persisted state, including consumed and expired invitations.
func RestoreInvitation(
	id InvitationID,
	userID UserID,
	digest string,
	expiresAt time.Time,
	consumed bool,
) (Invitation, error) {
	if id == "" || userID == "" || digest == "" || expiresAt.IsZero() {
		return Invitation{}, ErrInvalidInvitation
	}

	return Invitation{
		id:        id,
		userID:    userID,
		digest:    digest,
		expiresAt: expiresAt.UTC(),
		consumed:  consumed,
	}, nil
}

// Consume returns a consumed copy, leaving the original unchanged on failure.
func (i Invitation) Consume(now time.Time) (Invitation, error) {
	if i.id == "" {
		return Invitation{}, ErrInvalidInvitation
	}

	if i.consumed || !now.Before(i.expiresAt) {
		return Invitation{}, ErrInvitationGone
	}

	i.consumed = true

	return i, nil
}
