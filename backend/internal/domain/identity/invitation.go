package identity

import (
	"errors"
	"time"
)

const invitationLifetime = 72 * time.Hour

// InvitationID identifies a single-use invitation.
type InvitationID string

// OrganizationID identifies the organization receiving an invited member.
type OrganizationID string

// Invitation errors are mapped by application to stable problem codes.
var (
	ErrInvitationNotFound       = errors.New("identity: invitation not found")
	ErrInvitationGone           = errors.New("identity: invitation expired or consumed")
	ErrInvalidInvitation        = errors.New("identity: invalid invitation")
	ErrExternalIdentityConflict = errors.New("identity: external identity already linked")
	ErrExternalIdentityNotFound = errors.New("identity: external identity not found")
	ErrInvalidExternalIdentity  = errors.New("identity: invalid external identity")
	ErrOrganizationUnavailable  = errors.New("identity: organization cannot accept invitations")
)

// Invitation fixes a recipient and optionally an organization; only the token hash is stored.
type Invitation struct {
	id             InvitationID
	userID         UserID
	organizationID OrganizationID
	digest         string
	expiresAt      time.Time
	consumed       bool
}

// NewInvitation is shared with organization invitation issuance; an empty organization means a personal invitation.
func NewInvitation(
	id InvitationID,
	userID UserID,
	organizationID OrganizationID,
	digest string,
	now time.Time,
) (Invitation, error) {
	if now.IsZero() {
		return Invitation{}, ErrInvalidInvitation
	}

	return RestoreInvitation(
		id,
		userID,
		organizationID,
		digest,
		now.UTC().Add(invitationLifetime),
		false,
	)
}

// RestoreInvitation reconstructs persisted state including expired and consumed invitations.
func RestoreInvitation(
	id InvitationID,
	userID UserID,
	organizationID OrganizationID,
	digest string,
	expiresAt time.Time,
	consumed bool,
) (Invitation, error) {
	if id == "" || userID == "" || digest == "" || expiresAt.IsZero() {
		return Invitation{}, ErrInvalidInvitation
	}

	return Invitation{
		id:             id,
		userID:         userID,
		organizationID: organizationID,
		digest:         digest,
		expiresAt:      expiresAt.UTC(),
		consumed:       consumed,
	}, nil
}

// ID returns the invitation ID.
func (i Invitation) ID() InvitationID { return i.id }

// UserID returns the fixed recipient.
func (i Invitation) UserID() UserID { return i.userID }

// OrganizationID returns the optional organization.
func (i Invitation) OrganizationID() OrganizationID { return i.organizationID }

// Digest returns the token hash.
func (i Invitation) Digest() string { return i.digest }

// ExpiresAt returns the exclusive expiry time.
func (i Invitation) ExpiresAt() time.Time { return i.expiresAt }

// Consumed returns whether acceptance has completed.
func (i Invitation) Consumed() bool { return i.consumed }

// Consume returns a used copy, rejecting the exact expiry boundary and reuse.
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

// OrganizationAdmission is the current organization's invitation policy, read within the acceptance transaction.
type OrganizationAdmission struct {
	approved        bool
	invitationBased bool
	administrators  int
}

// NewOrganizationAdmission captures the persisted organization policy without exposing mutable state.
func NewOrganizationAdmission(
	approved, invitationBased bool,
	administrators int,
) OrganizationAdmission {
	return OrganizationAdmission{
		approved:        approved,
		invitationBased: invitationBased,
		administrators:  administrators,
	}
}

// CheckInvitation rejects unapproved organizations, GitHub-linked organizations and missing administrators.
func (p OrganizationAdmission) CheckInvitation() error {
	if !p.approved || !p.invitationBased || p.administrators <= 0 {
		return ErrOrganizationUnavailable
	}

	return nil
}
