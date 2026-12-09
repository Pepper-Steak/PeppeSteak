// Package identitytest supplies transactional test doubles; production code must not use it.
package identitytest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// Store is a serial, copy-on-write fake with rollback and commit fault injection.
type Store struct {
	mu            sync.Mutex
	Users         map[domain.UserID]domain.User
	Invitations   map[string]domain.Invitation
	Organizations map[domain.OrganizationID]domain.Organization
	Revoked       map[string]bool
	Failure       error
}

// NewStore initializes an owner and empty state.
func NewStore() *Store {
	return &Store{
		mu: sync.Mutex{},
		Users: map[domain.UserID]domain.User{
			"owner": domain.RestoreUser("owner", "Owner", domain.RoleOwner, nil, 1),
		},
		Invitations:   map[string]domain.Invitation{},
		Organizations: map[domain.OrganizationID]domain.Organization{},
		Revoked:       map[string]bool{},
		Failure:       nil,
	}
}

// Transact commits all changes together or discards them.
func (s *Store) Transact(_ context.Context, fn func(app.ManagementTransaction) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	copyStore := NewStore()
	copyStore.Users = maps.Clone(s.Users)
	copyStore.Invitations = maps.Clone(s.Invitations)
	copyStore.Organizations = maps.Clone(s.Organizations)
	copyStore.Revoked = maps.Clone(s.Revoked)

	err := fn(copyStore)
	if err != nil {
		return err
	}

	if s.Failure != nil {
		return s.Failure
	}

	s.Users, s.Invitations = copyStore.Users, copyStore.Invitations
	s.Organizations = copyStore.Organizations
	s.Revoked = copyStore.Revoked

	return nil
}

// FindUser returns the aggregate or not-found.
func (s *Store) FindUser(_ context.Context, id domain.UserID) (domain.User, error) {
	user, ok := s.Users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}

	return user, nil
}

// ListUsers returns the snapshot's users.
func (s *Store) ListUsers(context.Context) ([]domain.User, error) {
	users := make([]domain.User, 0, len(s.Users))
	for _, user := range s.Users {
		users = append(users, user)
	}

	return users, nil
}

// AddUser checks uniqueness.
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
				if left.ID() == right.ID() ||
					left.Issuer() == right.Issuer() && left.Subject() == right.Subject() {
					return domain.ErrExternalIdentityConflict
				}
			}
		}
	}

	s.Users[user.ID()] = user

	return nil
}

// FindInvitation looks up a digest, never plaintext.
func (s *Store) FindInvitation(_ context.Context, digest string) (domain.Invitation, error) {
	invitation, ok := s.Invitations[digest]
	if !ok {
		return domain.Invitation{}, domain.ErrInvitationNotFound
	}

	return invitation, nil
}

// SaveInvitation persists issuance or consumption.
func (s *Store) SaveInvitation(_ context.Context, invitation domain.Invitation) error {
	s.Invitations[invitation.Digest()] = invitation

	return nil
}

// FindUserByExternalIdentity finds the owner of an issuer/subject pair.
func (s *Store) FindUserByExternalIdentity(
	_ context.Context,
	issuer, subject string,
) (domain.User, error) {
	for _, user := range s.Users {
		for _, link := range user.ExternalIdentities() {
			if link.Issuer() == issuer && link.Subject() == subject {
				return user, nil
			}
		}
	}

	return domain.User{}, domain.ErrUserNotFound
}

// FindOrganization returns the aggregate or not-found.
func (s *Store) FindOrganization(
	_ context.Context,
	id domain.OrganizationID,
) (domain.Organization, error) {
	organization, ok := s.Organizations[id]
	if !ok {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}

	return organization, nil
}

// ListOrganizations returns organizations ordered by ID.
func (s *Store) ListOrganizations(context.Context) ([]domain.Organization, error) {
	ids := slices.Sorted(maps.Keys(s.Organizations))

	organizations := make([]domain.Organization, 0, len(ids))
	for _, id := range ids {
		organizations = append(organizations, s.Organizations[id])
	}

	return organizations, nil
}

// ListOrganizationsForUser returns the organizations containing the user.
func (s *Store) ListOrganizationsForUser(
	ctx context.Context, id domain.UserID,
) ([]domain.Organization, error) {
	organizations, err := s.ListOrganizations(ctx)

	return slices.DeleteFunc(organizations, func(organization domain.Organization) bool {
		_, ok := organization.Member(id)

		return !ok
	}), err
}

// HasPendingOrganizationApplication checks the applicant, independent of memberships.
func (s *Store) HasPendingOrganizationApplication(
	_ context.Context,
	id domain.UserID,
) (bool, error) {
	for orgID := range s.Organizations {
		organization := s.Organizations[orgID]

		if organization.Status() == domain.OrganizationStatusPending &&
			organization.ApplicantID() == id {
			return true, nil
		}
	}

	return false, nil
}

// AddOrganization checks uniqueness.
func (s *Store) AddOrganization(_ context.Context, organization *domain.Organization) error {
	if _, ok := s.Organizations[organization.ID()]; ok {
		return domain.ErrVersionConflict
	}

	s.Organizations[organization.ID()] = *organization

	return nil
}

// SaveOrganization applies optimistic locking.
func (s *Store) SaveOrganization(_ context.Context, organization *domain.Organization) error {
	stored, ok := s.Organizations[organization.ID()]
	if !ok || stored.Version() != organization.Version() {
		return domain.ErrVersionConflict
	}

	snapshot := snapshotOf(organization)
	snapshot.Version++
	s.Organizations[organization.ID()] = domain.RestoreOrganization(&snapshot)

	return nil
}

// DeleteOrganization removes an application and its invitations.
func (s *Store) DeleteOrganization(ctx context.Context, id domain.OrganizationID) error {
	delete(s.Organizations, id)

	return s.DeleteUnusedInvitations(ctx, id)
}

// UnusedInvitationIDs lists IDs of open organization invitations.
func (s *Store) UnusedInvitationIDs(
	_ context.Context,
	id domain.OrganizationID,
	now time.Time,
) ([]string, error) {
	ids := make([]string, 0)

	for _, invitation := range s.Invitations {
		if invitation.OrganizationID() == id && !invitation.Consumed() &&
			now.Before(invitation.ExpiresAt()) {
			ids = append(ids, string(invitation.ID()))
		}
	}

	slices.Sort(ids)

	return ids, nil
}

// DeleteUnusedInvitations drops unconsumed organization invitations.
func (s *Store) DeleteUnusedInvitations(_ context.Context, id domain.OrganizationID) error {
	maps.DeleteFunc(s.Invitations, func(_ string, invitation domain.Invitation) bool {
		return invitation.OrganizationID() == id && !invitation.Consumed()
	})

	return nil
}

// IsMember reports whether the user holds any route in the organization.
func (s *Store) IsMember(id domain.OrganizationID, userID domain.UserID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	organization, ok := s.Organizations[id]
	if !ok {
		return false
	}

	_, ok = organization.Member(userID)

	return ok
}

func snapshotOf(organization *domain.Organization) domain.OrganizationSnapshot {
	return domain.OrganizationSnapshot{
		ID:                 organization.ID(),
		Kind:               organization.Kind(),
		Name:               organization.Name(),
		Purpose:            organization.Purpose(),
		Status:             organization.Status(),
		ApplicantID:        organization.ApplicantID(),
		GoogleAccounts:     organization.GoogleAccounts(),
		WorkspaceCanCreate: organization.WorkspaceMembersCanCreate(),
		GitHubOrg:          organization.GitHubOrg(),
		Members:            organization.Members(),
		Excluded:           organization.Excluded(),
		CreatedAt:          organization.CreatedAt(),
		Version:            organization.Version(),
	}
}

// RevokeSession records server-side invalidation.
func (s *Store) RevokeSession(_ context.Context, reference string) error {
	s.Revoked[reference] = true

	return nil
}

// RevokeUserSessions invalidates all login methods for the user.
func (s *Store) RevokeUserSessions(_ context.Context, id domain.UserID) error {
	s.Revoked[string(id)] = true

	return nil
}

// Dependencies provides deterministic test-only time and tokens.
type Dependencies struct{ Counter atomic.Int64 }

// Now returns fixed UTC time.
func (*Dependencies) Now() time.Time { return time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC) }

// NewID returns a unique user-prefixed identifier.
func (d *Dependencies) NewID() string { return fmt.Sprintf("user-test-%d", d.Counter.Add(1)) }

// NewToken returns a unique long test token.
func (d *Dependencies) NewToken() (string, error) {
	return fmt.Sprintf("test-token-at-least-32-characters-%d", d.Counter.Add(1)), nil
}

// Digest produces the stored token hash.
func (*Dependencies) Digest(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// NewOrganizationID returns a unique organization identifier.
func (d *Dependencies) NewOrganizationID() string {
	return fmt.Sprintf("org-test-%d", d.Counter.Add(1))
}

// OrganizationState selects the seeded organization's approval, kind and administrators.
type OrganizationState struct {
	Approved        bool
	InvitationBased bool
	Administrators  int
}

// SeedOrganizationInvitation stores an organization in the requested state and an invitation to it.
func SeedOrganizationInvitation(store *Store, token string, state OrganizationState) error {
	deps := &Dependencies{Counter: atomic.Int64{}}
	store.Users["invited"] = domain.RestoreUser("invited", "Invited", domain.RoleBorrower, nil, 1)
	store.Users["founder"] = domain.RestoreUser("founder", "Founder", domain.RoleBorrower, nil, 1).
		WithPersonalInvitation()

	status, kind := domain.OrganizationStatusPending, domain.OrganizationKindInvitation
	if state.Approved {
		status = domain.OrganizationStatusApproved
	}

	if !state.InvitationBased {
		kind = domain.OrganizationKindGitHubOrg
	}

	store.Organizations["lab"] = domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:          "lab",
		Kind:        kind,
		Name:        "Lab",
		Purpose:     "research",
		Status:      status,
		ApplicantID: "founder",
		GoogleAccounts: domain.RestoreGoogleAccounts(
			domain.GoogleAccountsInvitedOnly,
			"",
		),
		WorkspaceCanCreate: false,
		GitHubOrg:          domain.RestoreGitHubOrg("", ""),
		Excluded:           nil,
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember(
				"founder",
				state.Administrators > 0,
				[]domain.Membership{
					domain.RestoreMembership(domain.MembershipRouteInvitation, time.Time{}),
				},
			),
		},
		CreatedAt: deps.Now(),
		Version:   1,
	})

	invitation, err := domain.NewInvitation(
		"org-invite",
		"invited",
		"lab",
		deps.Digest(token),
		deps.Now(),
	)
	if err != nil {
		return err
	}

	store.Invitations[invitation.Digest()] = invitation

	return nil
}
