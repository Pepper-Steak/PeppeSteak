package identity

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/sshkey"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/user"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Repository は Ent を使って User 集約を SQLite に保存する。
// Ent の型はこのパッケージ内に閉じ、呼び出し元にはドメインの型だけを返す。
type Repository struct {
	client *ent.Client
}

// NewRepository は Ent クライアントを受け取って Repository を作る。
func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// Add は新しい利用者と公開鍵を1つのトランザクションで保存する。
func (r *Repository) Add(ctx context.Context, account domain.User) error {
	return r.inTx(ctx, func(tx *ent.Tx) error {
		_, err := tx.User.Create().
			SetID(string(account.ID())).
			SetDisplayName(account.DisplayName()).
			SetRole(string(account.Role())).
			SetPersonalInvite(account.PersonallyInvited()).
			SetVersion(account.Version()).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("insert user: %w", err)
		}

		return insertKeys(ctx, tx, account.ID(), account.SSHKeys())
	})
}

// FindByID は利用者とその公開鍵を読み込む。
func (r *Repository) FindByID(ctx context.Context, id domain.UserID) (domain.User, error) {
	row, err := r.client.User.Get(ctx, string(id))
	if ent.IsNotFound(err) {
		return domain.User{}, domain.ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}

	keys, err := r.loadSSHKeys(ctx, id)
	if err != nil {
		return domain.User{}, err
	}

	account := domain.RestoreUser(
		domain.UserID(row.ID),
		row.DisplayName,
		domain.Role(row.Role),
		keys,
		row.Version,
	)
	if row.PersonalInvite {
		account = account.WithPersonalInvitation()
	}

	return account, nil
}

// Save は保存済みのバージョンが account.Version() と一致する場合に変更を保存する。
// WHERE 句でバージョンを比較するため、2つの書き込みが両方成功することはない。
func (r *Repository) Save(ctx context.Context, account domain.User) error {
	return r.inTx(ctx, func(tx *ent.Tx) error {
		updated, err := tx.User.Update().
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

		storedIDs, err := tx.SSHKey.Query().Where(sshkey.UserID(string(account.ID()))).IDs(ctx)
		if err != nil {
			return fmt.Errorf("list stored ssh keys: %w", err)
		}

		keys := account.SSHKeys()
		keepIDs := make([]string, 0, len(keys))
		added := make([]domain.SSHKey, 0, len(keys))

		for _, key := range keys {
			keepIDs = append(keepIDs, string(key.ID()))

			if !slices.Contains(storedIDs, string(key.ID())) {
				added = append(added, key)
			}
		}

		_, err = tx.SSHKey.Delete().
			Where(sshkey.UserID(string(account.ID())), sshkey.IDNotIn(keepIDs...)).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("delete ssh keys: %w", err)
		}

		return insertKeys(ctx, tx, account.ID(), added)
	})
}

func (r *Repository) loadSSHKeys(ctx context.Context, id domain.UserID) ([]domain.SSHKey, error) {
	keyRows, err := r.client.SSHKey.Query().
		Where(sshkey.UserID(string(id))).
		Order(ent.Asc(sshkey.FieldCreatedAt), ent.Asc(sshkey.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list ssh keys: %w", err)
	}

	keys := make([]domain.SSHKey, 0, len(keyRows))

	for _, keyRow := range keyRows {
		publicKey, err := domain.NewSSHPublicKey(keyRow.Algorithm, keyRow.KeyData)
		if err != nil {
			return nil, fmt.Errorf("stored ssh key %s is invalid: %w", keyRow.ID, err)
		}

		keys = append(
			keys,
			domain.RestoreSSHKey(
				domain.SSHKeyID(keyRow.ID),
				keyRow.Name,
				publicKey,
				keyRow.CreatedAt,
			),
		)
	}

	return keys, nil
}

func insertKeys(ctx context.Context, tx *ent.Tx, owner domain.UserID, keys []domain.SSHKey) error {
	for _, key := range keys {
		_, err := tx.SSHKey.Create().
			SetID(string(key.ID())).
			SetUserID(string(owner)).
			SetName(key.Name()).
			SetAlgorithm(key.PublicKey().Algorithm()).
			SetKeyData(key.PublicKey().Blob()).
			SetFingerprint(key.PublicKey().Fingerprint()).
			SetCreatedAt(key.CreatedAt()).
			Save(ctx)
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
	if !ent.IsConstraintError(err) {
		return false
	}

	var sqliteError *sqlite.Error
	if !errors.As(err, &sqliteError) || sqliteError.Code() != sqlite3.SQLITE_CONSTRAINT_UNIQUE {
		return false
	}

	return strings.Contains(sqliteError.Error(), "identity_ssh_keys.fingerprint")
}

// inTx は fn をトランザクション内で実行し、成功した場合だけコミットする。
func (r *Repository) inTx(ctx context.Context, fn func(*ent.Tx) error) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	err = fn(tx)
	if err != nil {
		return errors.Join(err, rollback(tx))
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func rollback(tx *ent.Tx) error {
	err := tx.Rollback()
	if err != nil {
		return fmt.Errorf("rollback transaction: %w", err)
	}

	return nil
}
