package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	identitysql "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/sqlc"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Repository は sqlc で生成した query を使って User 集約を SQLite に保存する。
type Repository struct {
	db *sql.DB
}

// NewRepository は開いている SQLite データベースから Repository を作る。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// Add は新しい利用者と公開鍵を1つのトランザクションで保存する。
func (r *Repository) Add(ctx context.Context, account domain.User) error {
	return r.inTx(ctx, func(queries *identitysql.Queries) error {
		err := queries.AddUser(ctx, identitysql.AddUserParams{
			ID: string(
				account.ID(),
			),
			DisplayName:    account.DisplayName(),
			Role:           string(account.Role()),
			PersonalInvite: account.PersonallyInvited(),
			Version:        int64(account.Version()),
		})
		if err != nil {
			return fmt.Errorf("insert user: %w", err)
		}

		return insertKeys(ctx, queries, account.ID(), account.SSHKeys())
	})
}

// FindByID は利用者とその公開鍵を読み込む。
func (r *Repository) FindByID(ctx context.Context, id domain.UserID) (domain.User, error) {
	row, err := identitysql.New(r.db).GetUser(ctx, string(id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}

	keys, err := loadSSHKeys(ctx, identitysql.New(r.db), domain.UserID(row.ID))
	if err != nil {
		return domain.User{}, err
	}

	account := domain.RestoreUser(
		domain.UserID(row.ID), row.DisplayName, domain.Role(row.Role), keys, int(row.Version),
	)
	if row.PersonalInvite {
		account = account.WithPersonalInvitation()
	}

	return account, nil
}

// Save は保存済みのバージョンが account.Version() と一致する場合に変更を保存する。
func (r *Repository) Save(ctx context.Context, account domain.User) error {
	return r.inTx(ctx, func(queries *identitysql.Queries) error {
		updated, err := queries.UpdateUser(ctx, identitysql.UpdateUserParams{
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

		err = queries.DeleteUserSSHKeys(ctx, string(account.ID()))
		if err != nil {
			return fmt.Errorf("delete ssh keys: %w", err)
		}

		return insertKeys(ctx, queries, account.ID(), account.SSHKeys())
	})
}

func loadSSHKeys(
	ctx context.Context,
	queries *identitysql.Queries,
	id domain.UserID,
) ([]domain.SSHKey, error) {
	keyRows, err := queries.ListUserSSHKeys(ctx, string(id))
	if err != nil {
		return nil, fmt.Errorf("list ssh keys: %w", err)
	}

	keys := make([]domain.SSHKey, 0, len(keyRows))
	for i := range keyRows {
		keyRow := &keyRows[i]

		publicKey, err := domain.NewSSHPublicKey(keyRow.Algorithm, keyRow.KeyData)
		if err != nil {
			return nil, fmt.Errorf("stored ssh key %s is invalid: %w", keyRow.ID, err)
		}

		keys = append(keys, domain.RestoreSSHKey(
			domain.SSHKeyID(keyRow.ID), keyRow.Name, publicKey, keyRow.CreatedAt,
		))
	}

	return keys, nil
}

func insertKeys(
	ctx context.Context,
	queries *identitysql.Queries,
	owner domain.UserID,
	keys []domain.SSHKey,
) error {
	for _, key := range keys {
		err := queries.AddSSHKey(ctx, identitysql.AddSSHKeyParams{
			ID: string(key.ID()), UserID: string(owner), Name: key.Name(),
			Algorithm: key.PublicKey().Algorithm(), KeyData: key.PublicKey().Blob(),
			Fingerprint: key.PublicKey().Fingerprint(), CreatedAt: key.CreatedAt(),
		})
		if isFingerprintUniqueConstraint(err) {
			return domain.ErrFingerprintTaken
		}

		if err != nil {
			return fmt.Errorf("insert ssh key: %w", err)
		}
	}

	return nil
}

func isFingerprintUniqueConstraint(err error) bool {
	if !isIdentityConstraintError(err) {
		return false
	}

	var sqliteError *sqlite.Error
	if !errors.As(err, &sqliteError) || sqliteError.Code() != sqlite3.SQLITE_CONSTRAINT_UNIQUE {
		return false
	}

	return strings.Contains(sqliteError.Error(), "identity_ssh_keys.fingerprint")
}

func isIdentityConstraintError(err error) bool {
	var sqliteError *sqlite.Error
	if !errors.As(err, &sqliteError) {
		return false
	}

	return sqliteError.Code()&0xff == sqlite3.SQLITE_CONSTRAINT
}

func (r *Repository) inTx(ctx context.Context, fn func(*identitysql.Queries) error) error {
	err := database.Transact(ctx, r.db, func(tx *sql.Tx) error {
		return fn(identitysql.New(tx))
	})
	if err != nil {
		return err
	}

	return nil
}
