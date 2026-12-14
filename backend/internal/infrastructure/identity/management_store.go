package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	identitysql "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/sqlc"
)

// ManagementStore persists identity changes in a single SQLite transaction.
type ManagementStore struct{ db *sql.DB }

// NewManagementStore creates an identity management store.
func NewManagementStore(db *sql.DB) *ManagementStore { return &ManagementStore{db: db} }

// Transact executes a management operation atomically.
func (s *ManagementStore) Transact(
	ctx context.Context,
	fn func(app.ManagementTransaction) error,
) error {
	err := database.Transact(ctx, s.db, func(tx *sql.Tx) error {
		return fn(&managementTransaction{queries: identitysql.New(tx)})
	})
	if err != nil {
		return managementConflict(err)
	}

	return nil
}

// managementConflict は別の書き込みと重なった SQLite のエラーを版の競合として扱い、再試行させる。
func managementConflict(err error) error {
	if database.IsBusy(err) {
		return domain.ErrVersionConflict
	}

	return err
}

type managementTransaction struct{ queries *identitysql.Queries }

func (m *managementTransaction) FindUser(
	ctx context.Context,
	id domain.UserID,
) (domain.User, error) {
	row, err := m.queries.GetUser(ctx, string(id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}

	keys, err := loadSSHKeys(ctx, m.queries, id)
	if err != nil {
		return domain.User{}, err
	}

	links, err := loadExternalIdentities(ctx, m.queries, id)
	if err != nil {
		return domain.User{}, err
	}

	account := domain.RestoreUserWithIdentities(
		domain.UserID(
			row.ID,
		),
		row.DisplayName,
		domain.Role(row.Role),
		keys,
		links,
		int(row.Version),
	)
	if row.PersonalInvite {
		account = account.WithPersonalInvitation()
	}

	return account, nil
}

func (m *managementTransaction) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := m.queries.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	users := make([]domain.User, 0, len(rows))
	for _, row := range rows {
		account, findErr := m.FindUser(ctx, domain.UserID(row.ID))
		if findErr != nil {
			return nil, findErr
		}

		users = append(users, account)
	}

	return users, nil
}

func (m *managementTransaction) AddUser(ctx context.Context, account domain.User) error {
	err := m.queries.AddUser(ctx, identitysql.AddUserParams{
		ID: string(account.ID()), DisplayName: account.DisplayName(), Role: string(account.Role()),
		PersonalInvite: account.PersonallyInvited(), Version: int64(account.Version()),
	})
	if isIdentityConstraintError(err) {
		return domain.ErrVersionConflict
	}

	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	err = insertKeys(ctx, m.queries, account.ID(), account.SSHKeys())
	if err != nil {
		return err
	}

	for _, link := range account.ExternalIdentities() {
		err = insertExternalIdentity(ctx, m.queries, account.ID(), link)
		if err != nil {
			return err
		}
	}

	return nil
}

func (m *managementTransaction) SaveUser(ctx context.Context, account domain.User) error {
	updated, err := m.queries.UpdateUser(ctx, identitysql.UpdateUserParams{
		DisplayName: account.DisplayName(),
		ID:          string(account.ID()),
		Version:     int64(account.Version()),
	})
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}

	if updated == 0 {
		return domain.ErrVersionConflict
	}

	err = m.queries.DeleteUserExternalIdentities(ctx, string(account.ID()))
	if err != nil {
		return fmt.Errorf("delete external identities: %w", err)
	}

	for _, link := range account.ExternalIdentities() {
		err = insertExternalIdentity(ctx, m.queries, account.ID(), link)
		if err != nil {
			return err
		}
	}

	return nil
}

func (m *managementTransaction) FindInvitation(
	ctx context.Context,
	digest string,
) (domain.Invitation, error) {
	return findInvitation(ctx, m.queries, digest)
}

func (m *managementTransaction) SaveInvitation(
	ctx context.Context,
	value domain.Invitation,
) error {
	if !value.Consumed() {
		return insertInvitation(ctx, m.queries, value)
	}

	count, err := m.queries.ConsumeInvitation(ctx, identitysql.ConsumeInvitationParams{
		ID: string(value.ID()), Digest: value.Digest(),
	})
	if err != nil {
		return fmt.Errorf("consume invitation: %w", err)
	}

	if count == 0 {
		return domain.ErrVersionConflict
	}

	return nil
}

func (m *managementTransaction) FindUserByExternalIdentity(
	ctx context.Context,
	issuer, subject string,
) (domain.User, error) {
	row, err := m.queries.FindExternalIdentityByIssuerSubject(ctx,
		identitysql.FindExternalIdentityByIssuerSubjectParams{Issuer: issuer, Subject: subject},
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("find external identity: %w", err)
	}

	return m.FindUser(ctx, domain.UserID(row.UserID))
}

func (m *managementTransaction) FindOrganization(
	ctx context.Context,
	id domain.OrganizationID,
) (domain.Organization, error) {
	return queryTables(m.queries).find(ctx, id)
}

func (m *managementTransaction) ListOrganizations(
	ctx context.Context,
) ([]domain.Organization, error) {
	return queryTables(m.queries).list(ctx)
}

func (m *managementTransaction) ListOrganizationsForUser(
	ctx context.Context,
	id domain.UserID,
) ([]domain.Organization, error) {
	return queryTables(m.queries).listForUser(ctx, id)
}

func (m *managementTransaction) HasPendingOrganizationApplication(
	ctx context.Context,
	id domain.UserID,
) (bool, error) {
	exists, err := m.queries.HasPendingOrganizationApplication(ctx, string(id))
	if err != nil {
		return false, fmt.Errorf("find pending organization application: %w", err)
	}

	return exists, nil
}

func (m *managementTransaction) AddOrganization(
	ctx context.Context,
	value *domain.Organization,
) error {
	return insertOrganization(ctx, m.queries, value)
}

func (m *managementTransaction) SaveOrganization(
	ctx context.Context,
	value *domain.Organization,
) error {
	return saveOrganization(ctx, m.queries, value)
}

func (m *managementTransaction) DeleteOrganization(
	ctx context.Context,
	id domain.OrganizationID,
) error {
	return deleteOrganization(ctx, m.queries, id)
}

func (m *managementTransaction) UnusedInvitationIDs(
	ctx context.Context,
	id domain.OrganizationID,
	now time.Time,
) ([]string, error) {
	return unusedInvitationIDs(ctx, m.queries, id, now)
}

func (m *managementTransaction) DeleteUnusedInvitations(
	ctx context.Context,
	id domain.OrganizationID,
) error {
	return deleteUnusedInvitations(ctx, m.queries, id)
}

// RevokeSession has no session table yet; persistent sessions are not implemented.
func (*managementTransaction) RevokeSession(context.Context, string) error {
	return app.ErrSessionStoreUnavailable
}

// RevokeUserSessions has no session table yet; persistent sessions are not implemented.
func (*managementTransaction) RevokeUserSessions(context.Context, domain.UserID) error {
	return app.ErrSessionStoreUnavailable
}
