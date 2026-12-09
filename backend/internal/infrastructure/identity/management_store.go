package identity

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/externalidentity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/invitation"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/organization"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/sshkey"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/user"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var errManagementUnavailable = errors.New(
	"identity: session storage is not connected",
)

// ManagementStore persists identity changes in a single SQLite transaction.
type ManagementStore struct{ client *ent.Client }

// NewManagementStore creates an identity management store.
func NewManagementStore(
	client *ent.Client,
) *ManagementStore {
	return &ManagementStore{client: client}
}

// Transact executes a management operation atomically.
func (s *ManagementStore) Transact(
	ctx context.Context,
	fn func(app.ManagementTransaction) error,
) error {
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin management transaction: %w", err)
	}

	err = fn(&managementTransaction{tx: tx})
	if err != nil {
		return errors.Join(managementConflict(err), rollback(tx))
	}

	err = tx.Commit()
	if err != nil {
		return managementConflict(fmt.Errorf("commit management transaction: %w", err))
	}

	return nil
}

func managementConflict(err error) error {
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) &&
		(sqliteErr.Code()&0xff == sqlite3.SQLITE_BUSY || sqliteErr.Code()&0xff == sqlite3.SQLITE_LOCKED) {
		return domain.ErrVersionConflict
	}

	return err
}

type managementTransaction struct{ tx *ent.Tx }

func (m *managementTransaction) FindUser(
	ctx context.Context,
	id domain.UserID,
) (domain.User, error) {
	row, err := m.tx.User.Get(ctx, string(id))
	if ent.IsNotFound(err) {
		return domain.User{}, domain.ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}

	keyRows, err := m.tx.SSHKey.Query().Where(sshkey.UserIDEQ(string(id))).All(ctx)
	if err != nil {
		return domain.User{}, fmt.Errorf("list keys: %w", err)
	}

	keys := make([]domain.SSHKey, 0, len(keyRows))
	for _, key := range keyRows {
		publicKey, keyErr := domain.NewSSHPublicKey(key.Algorithm, key.KeyData)
		if keyErr != nil {
			return domain.User{}, fmt.Errorf("restore key: %w", keyErr)
		}

		keys = append(
			keys,
			domain.RestoreSSHKey(domain.SSHKeyID(key.ID), key.Name, publicKey, key.CreatedAt),
		)
	}

	links, err := loadExternalIdentities(ctx, m.tx, id)
	if err != nil {
		return domain.User{}, err
	}

	account := domain.RestoreUserWithIdentities(
		id,
		row.DisplayName,
		domain.Role(row.Role),
		keys,
		links,
		row.Version,
	)
	if row.PersonalInvite {
		account = account.WithPersonalInvitation()
	}

	return account, nil
}

func (m *managementTransaction) ListUsers(ctx context.Context) ([]domain.User, error) {
	ids, err := m.tx.User.Query().Order(ent.Asc(user.FieldID)).IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	users := make([]domain.User, 0, len(ids))
	for _, id := range ids {
		account, findErr := m.FindUser(ctx, domain.UserID(id))
		if findErr != nil {
			return nil, findErr
		}

		users = append(users, account)
	}

	return users, nil
}

func (m *managementTransaction) AddUser(ctx context.Context, account domain.User) error {
	_, err := m.tx.User.Create().
		SetID(string(account.ID())).
		SetDisplayName(account.DisplayName()).
		SetRole(string(account.Role())).
		SetPersonalInvite(account.PersonallyInvited()).
		SetVersion(account.Version()).
		Save(ctx)
	if ent.IsConstraintError(err) {
		return domain.ErrVersionConflict
	}

	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	err = insertKeys(ctx, m.tx, account.ID(), account.SSHKeys())
	if err != nil {
		return err
	}

	for _, link := range account.ExternalIdentities() {
		err = insertExternalIdentity(ctx, m.tx, account.ID(), link)
		if err != nil {
			return err
		}
	}

	return nil
}

func (m *managementTransaction) SaveUser(ctx context.Context, account domain.User) error {
	updated, err := m.tx.User.Update().
		Where(user.ID(string(account.ID())), user.Version(account.Version())).
		SetDisplayName(account.DisplayName()).
		SetVersion(account.Version() + 1).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}

	if updated == 0 {
		return domain.ErrVersionConflict
	}

	existing, err := loadExternalIdentities(ctx, m.tx, account.ID())
	if err != nil {
		return err
	}

	links := account.ExternalIdentities()

	keep := make([]string, 0, len(links))
	for _, link := range links {
		keep = append(keep, string(link.ID()))
	}

	_, err = m.tx.ExternalIdentity.Delete().
		Where(externalidentity.UserIDEQ(string(account.ID())), externalidentity.IDNotIn(keep...)).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete external identities: %w", err)
	}

	for _, link := range links {
		if slices.ContainsFunc(
			existing,
			func(old domain.ExternalIdentity) bool { return old.ID() == link.ID() },
		) {
			continue
		}

		insertErr := insertExternalIdentity(ctx, m.tx, account.ID(), link)
		if insertErr != nil {
			return insertErr
		}
	}

	return nil
}

func (m *managementTransaction) FindInvitation(
	ctx context.Context,
	digest string,
) (domain.Invitation, error) {
	return findInvitation(ctx, m.tx, digest)
}

func (m *managementTransaction) SaveInvitation(ctx context.Context, value domain.Invitation) error {
	if !value.Consumed() {
		return insertInvitation(ctx, m.tx, value)
	}

	count, err := m.tx.Invitation.Update().
		Where(invitation.IDEQ(string(value.ID())), invitation.DigestEQ(value.Digest()), invitation.ConsumedEQ(false)).
		SetConsumed(true).
		Save(ctx)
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
	row, err := m.tx.ExternalIdentity.Query().
		Where(externalidentity.IssuerEQ(issuer), externalidentity.SubjectEQ(subject)).
		Only(ctx)
	if ent.IsNotFound(err) {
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
	return txTables(m.tx).find(ctx, id)
}

func (m *managementTransaction) ListOrganizations(
	ctx context.Context,
) ([]domain.Organization, error) {
	return txTables(m.tx).list(ctx)
}

func (m *managementTransaction) ListOrganizationsForUser(
	ctx context.Context, id domain.UserID,
) ([]domain.Organization, error) {
	return txTables(m.tx).listForUser(ctx, id)
}

func (m *managementTransaction) HasPendingOrganizationApplication(
	ctx context.Context, id domain.UserID,
) (bool, error) {
	exists, err := m.tx.Organization.Query().Where(
		organization.ApplicantIDEQ(string(id)),
		organization.StatusEQ(string(domain.OrganizationStatusPending)),
	).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("find pending organization application: %w", err)
	}

	return exists, nil
}

func (m *managementTransaction) AddOrganization(
	ctx context.Context,
	value *domain.Organization,
) error {
	return insertOrganization(ctx, m.tx, value)
}

func (m *managementTransaction) SaveOrganization(
	ctx context.Context,
	value *domain.Organization,
) error {
	return saveOrganization(ctx, m.tx, value)
}

func (m *managementTransaction) DeleteOrganization(
	ctx context.Context,
	id domain.OrganizationID,
) error {
	return deleteOrganization(ctx, m.tx, id)
}

func (m *managementTransaction) UnusedInvitationIDs(
	ctx context.Context,
	id domain.OrganizationID,
	now time.Time,
) ([]string, error) {
	return unusedInvitationIDs(ctx, m.tx, id, now)
}

func (m *managementTransaction) DeleteUnusedInvitations(
	ctx context.Context,
	id domain.OrganizationID,
) error {
	return deleteUnusedInvitations(ctx, m.tx, id)
}

func (*managementTransaction) RevokeSession(context.Context, string) error {
	return errManagementUnavailable
}

func (*managementTransaction) RevokeUserSessions(context.Context, domain.UserID) error {
	return errManagementUnavailable
}
