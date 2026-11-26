package identity

import (
	"slices"
	"strings"
	"time"
)

// ExternalIdentityID identifies a link independently of its provider subject.
type ExternalIdentityID string

// ExternalIdentity contains the server-verified provider identity.
type ExternalIdentity struct {
	id       ExternalIdentityID
	issuer   string
	subject  string
	name     string
	linkedAt time.Time
}

// NewExternalIdentity accepts verified values from the external authentication port.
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
		id:       id,
		issuer:   issuer,
		subject:  subject,
		name:     name,
		linkedAt: now.UTC(),
	}, nil
}

// ID returns the link ID.
func (e ExternalIdentity) ID() ExternalIdentityID { return e.id }

// Issuer returns the verified issuer.
func (e ExternalIdentity) Issuer() string { return e.issuer }

// Subject returns the private provider subject.
func (e ExternalIdentity) Subject() string { return e.subject }

// DisplayName returns the name captured on linking.
func (e ExternalIdentity) DisplayName() string { return e.name }

// LinkedAt returns the linking timestamp.
func (e ExternalIdentity) LinkedAt() time.Time { return e.linkedAt }

// ExternalIdentities returns a defensive copy.
func (u User) ExternalIdentities() []ExternalIdentity { return slices.Clone(u.identities) }

// RestoreUserWithIdentities restores the full aggregate, including links on SSH-key updates.
func RestoreUserWithIdentities(
	id UserID,
	name string,
	role Role,
	keys []SSHKey,
	links []ExternalIdentity,
	version int,
) User {
	user := RestoreUser(id, name, role, keys, version)
	user.identities = slices.Clone(links)

	return user
}

// LinkExternalIdentity rejects duplicate links. Global uniqueness is also enforced by persistence.
func (u *User) LinkExternalIdentity(link ExternalIdentity) error {
	if link.id == "" {
		return ErrInvalidExternalIdentity
	}

	for _, existing := range u.identities {
		if existing.id == link.id ||
			existing.issuer == link.issuer && existing.subject == link.subject {
			return ErrExternalIdentityConflict
		}
	}

	u.identities = append(slices.Clip(u.identities), link)

	return nil
}

// UnlinkExternalIdentity refuses IDs belonging to other users.
func (u *User) UnlinkExternalIdentity(id ExternalIdentityID) error {
	index := slices.IndexFunc(u.identities, func(e ExternalIdentity) bool { return e.id == id })
	if index < 0 {
		return ErrExternalIdentityNotFound
	}

	u.identities = slices.Delete(slices.Clone(u.identities), index, index+1)

	return nil
}
