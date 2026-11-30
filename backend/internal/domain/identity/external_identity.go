package identity

import (
	"slices"
	"strings"
	"time"
)

// ExternalIdentityID identifies a link, not the provider's subject.
type ExternalIdentityID string

// ExternalIdentity is a verified issuer/subject pair linked to one user.
type ExternalIdentity struct {
	id          ExternalIdentityID
	issuer      string
	subject     string
	displayName string
	linkedAt    time.Time
}

// NewExternalIdentity accepts values verified by the authentication adapter.
func NewExternalIdentity(
	id ExternalIdentityID,
	issuer, subject, name string,
	now time.Time,
) (ExternalIdentity, error) {
	if id == "" || strings.TrimSpace(issuer) == "" || strings.TrimSpace(subject) == "" ||
		now.IsZero() {
		return ExternalIdentity{}, ErrInvalidExternalIdentity
	}

	return ExternalIdentity{
		id:          id,
		issuer:      issuer,
		subject:     subject,
		displayName: name,
		linkedAt:    now.UTC(),
	}, nil
}

// ID returns the link identifier.
func (e ExternalIdentity) ID() ExternalIdentityID { return e.id }

// Issuer returns the verified issuer.
func (e ExternalIdentity) Issuer() string { return e.issuer }

// Subject returns the stable provider identifier; it must not appear in public DTOs.
func (e ExternalIdentity) Subject() string { return e.subject }

// DisplayName returns the name captured at linking time.
func (e ExternalIdentity) DisplayName() string { return e.displayName }

// LinkedAt returns the linking time.
func (e ExternalIdentity) LinkedAt() time.Time { return e.linkedAt }

// ExternalIdentities returns a defensive copy of the user's links.
func (u User) ExternalIdentities() []ExternalIdentity { return slices.Clone(u.identities) }

// RestoreUserWithIdentities restores all parts of the user aggregate without losing links on SSH-key updates.
func RestoreUserWithIdentities(
	id UserID,
	name string,
	role Role,
	keys []SSHKey,
	links []ExternalIdentity,
	version int,
) User {
	u := RestoreUser(id, name, role, keys, version)
	u.identities = slices.Clone(links)

	return u
}

// LinkExternalIdentity enforces uniqueness within the aggregate. The store enforces global uniqueness.
func (u *User) LinkExternalIdentity(identity ExternalIdentity) error {
	if identity.id == "" {
		return ErrInvalidExternalIdentity
	}

	for _, existing := range u.identities {
		if existing.id == identity.id ||
			existing.issuer == identity.issuer && existing.subject == identity.subject {
			return ErrExternalIdentityConflict
		}
	}

	u.identities = append(slices.Clip(u.identities), identity)

	return nil
}

// UnlinkExternalIdentity removes only a link owned by this user.
func (u *User) UnlinkExternalIdentity(id ExternalIdentityID) error {
	index := slices.IndexFunc(u.identities, func(e ExternalIdentity) bool { return e.id == id })
	if index < 0 {
		return ErrExternalIdentityNotFound
	}

	u.identities = slices.Delete(slices.Clone(u.identities), index, index+1)

	return nil
}
