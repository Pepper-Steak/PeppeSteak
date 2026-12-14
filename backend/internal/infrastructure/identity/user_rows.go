package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	identitysql "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/sqlc"
)

// loadUser は利用者の集約を、公開鍵と外部 ID を含めて丸ごと読み込む。
func loadUser(
	ctx context.Context,
	queries *identitysql.Queries,
	id domain.UserID,
) (domain.User, error) {
	row, err := queries.GetUser(ctx, string(id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}

	keys, err := loadSSHKeys(ctx, queries, id)
	if err != nil {
		return domain.User{}, err
	}

	links, err := loadExternalIdentities(ctx, queries, id)
	if err != nil {
		return domain.User{}, err
	}

	account := domain.RestoreUserWithIdentities(
		domain.UserID(row.ID),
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

// insertUser は新しい利用者の集約を、公開鍵と外部 ID を含めて保存する。同じ ID の利用者がいれば
// domain.ErrVersionConflict を返す。
func insertUser(ctx context.Context, queries *identitysql.Queries, account domain.User) error {
	err := queries.AddUser(ctx, identitysql.AddUserParams{
		ID:             string(account.ID()),
		DisplayName:    account.DisplayName(),
		Role:           string(account.Role()),
		PersonalInvite: account.PersonallyInvited(),
		Version:        int64(account.Version()),
	})
	if isIdentityConstraintError(err) {
		return domain.ErrVersionConflict
	}

	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	return insertParts(ctx, queries, account)
}

// updateUser は保存済みの版が account.Version() と一致するときだけ、利用者の集約を公開鍵と外部 ID を
// 含めて丸ごと置き換える。一致しなければ domain.ErrVersionConflict を返す。
func updateUser(ctx context.Context, queries *identitysql.Queries, account domain.User) error {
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

	err = queries.DeleteUserExternalIdentities(ctx, string(account.ID()))
	if err != nil {
		return fmt.Errorf("delete external identities: %w", err)
	}

	return insertParts(ctx, queries, account)
}

func insertParts(ctx context.Context, queries *identitysql.Queries, account domain.User) error {
	err := insertKeys(ctx, queries, account.ID(), account.SSHKeys())
	if err != nil {
		return err
	}

	for _, link := range account.ExternalIdentities() {
		err = insertExternalIdentity(ctx, queries, account.ID(), link)
		if err != nil {
			return err
		}
	}

	return nil
}
