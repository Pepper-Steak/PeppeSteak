// Package identitytest provides transaction fakes for identity behavior tests only.
package identitytest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"sync"
	"sync/atomic"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// Store serializes copy-on-write transactions and can inject a commit failure.
type Store struct {
	mu          sync.Mutex
	Users       map[domain.UserID]domain.User
	Invitations map[string]domain.Invitation
	Revoked     map[string]bool
	Failure     error
}

// NewStore returns an empty transaction fake.
func NewStore() *Store {
	return &Store{
		mu:          sync.Mutex{},
		Users:       map[domain.UserID]domain.User{},
		Invitations: map[string]domain.Invitation{},
		Revoked:     map[string]bool{},
		Failure:     nil,
	}
}

// SeedOwner initializes the owner used by HTTP tests.
func SeedOwner(s *Store) {
	s.Users["owner"] = domain.RestoreUser("owner", "Owner", domain.RoleOwner, nil, 1)
}

// Transact discards all changes on callback or commit failure.
func (s *Store) Transact(_ context.Context, fn func(app.ManagementTransaction) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	copyStore := NewStore()
	copyStore.Users = maps.Clone(s.Users)
	copyStore.Invitations = maps.Clone(s.Invitations)
	copyStore.Revoked = maps.Clone(s.Revoked)

	err := fn(copyStore)
	if err != nil {
		return err
	}

	if s.Failure != nil {
		return s.Failure
	}

	s.Users, s.Invitations, s.Revoked = copyStore.Users, copyStore.Invitations, copyStore.Revoked

	return nil
}

// FindUser returns the current aggregate.
func (s *Store) FindUser(_ context.Context, id domain.UserID) (domain.User, error) {
	user, ok := s.Users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}

	return user, nil
}

// ListUsers returns all aggregates.
func (s *Store) ListUsers(context.Context) ([]domain.User, error) {
	users := make([]domain.User, 0, len(s.Users))
	for _, user := range s.Users {
		users = append(users, user)
	}

	return users, nil
}

// AddUser rejects duplicate IDs.
func (s *Store) AddUser(ctx context.Context, user domain.User) error {
	if _, ok := s.Users[user.ID()]; ok {
		return domain.ErrVersionConflict
	}

	return s.SaveUser(ctx, user)
}

// SaveUser enforces global external identity uniqueness.
func (s *Store) SaveUser(_ context.Context, user domain.User) error {
	for id, existing := range s.Users {
		if id == user.ID() {
			continue
		}

		for _, left := range existing.ExternalIdentities() {
			for _, right := range user.ExternalIdentities() {
				if left.Issuer() == right.Issuer() && left.Subject() == right.Subject() {
					return domain.ErrExternalIdentityConflict
				}
			}
		}
	}

	s.Users[user.ID()] = user

	return nil
}

// FindInvitation looks up only a digest.
func (s *Store) FindInvitation(_ context.Context, digest string) (domain.Invitation, error) {
	i, ok := s.Invitations[digest]
	if !ok {
		return domain.Invitation{}, domain.ErrInvitationNotFound
	}

	return i, nil
}

// SaveInvitation stores the consumed state with the target user.
func (s *Store) SaveInvitation(_ context.Context, invitation domain.Invitation) error {
	s.Invitations[invitation.Digest()] = invitation

	return nil
}

// RevokeSession records invalidation of a verified reference.
func (s *Store) RevokeSession(_ context.Context, reference string) error {
	s.Revoked[reference] = true

	return nil
}

// RevokeUserSessions records invalidation of every user session.
func (s *Store) RevokeUserSessions(_ context.Context, id domain.UserID) error {
	s.Revoked[string(id)] = true

	return nil
}

// Dependencies supplies deterministic test time and unique tokens; never use in production.
type Dependencies struct{ Counter atomic.Int64 }

// Now returns fixed UTC time.
func (*Dependencies) Now() time.Time { return time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC) }

// NewID returns a unique test identifier.
func (d *Dependencies) NewID() string { return fmt.Sprintf("id-%d", d.Counter.Add(1)) }

// NewToken returns a long deterministic test token.
func (d *Dependencies) NewToken() (string, error) {
	return fmt.Sprintf("test-token-with-at-least-32-characters-%d", d.Counter.Add(1)), nil
}

// Digest hashes the token so tests can detect accidental plaintext storage.
func (*Dependencies) Digest(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
