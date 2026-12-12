package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	identitysql "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/sqlc"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func findInvitation(
	ctx context.Context,
	queries *identitysql.Queries,
	digest string,
) (domain.Invitation, error) {
	row, err := queries.FindInvitationByDigest(ctx, digest)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Invitation{}, domain.ErrInvitationNotFound
	}

	if err != nil {
		return domain.Invitation{}, fmt.Errorf("find invitation: %w", err)
	}

	return domain.RestoreInvitation(
		domain.InvitationID(row.ID), domain.UserID(row.UserID),
		domain.OrganizationID(row.OrganizationID), row.Digest, row.ExpiresAt, row.Consumed,
	)
}

func insertInvitation(
	ctx context.Context,
	queries *identitysql.Queries,
	value domain.Invitation,
) error {
	err := queries.AddInvitation(ctx, identitysql.AddInvitationParams{
		ID: string(value.ID()), UserID: string(value.UserID()),
		OrganizationID: string(value.OrganizationID()), Digest: value.Digest(),
		ExpiresAt: value.ExpiresAt(), Consumed: value.Consumed(),
	})
	if err != nil {
		return fmt.Errorf("insert invitation: %w", err)
	}

	return nil
}

func loadExternalIdentities(
	ctx context.Context,
	queries *identitysql.Queries,
	userID domain.UserID,
) ([]domain.ExternalIdentity, error) {
	rows, err := queries.ListUserExternalIdentities(ctx, string(userID))
	if err != nil {
		return nil, fmt.Errorf("list external identities: %w", err)
	}

	links := make([]domain.ExternalIdentity, 0, len(rows))
	for i := range rows {
		row := &rows[i]

		link, err := domain.NewExternalIdentity(
			domain.ExternalIdentityID(row.ID), row.Issuer, row.Subject,
			row.DisplayName, row.LinkedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("restore external identity: %w", err)
		}

		links = append(links, link)
	}

	return links, nil
}

func insertExternalIdentity(
	ctx context.Context,
	queries *identitysql.Queries,
	userID domain.UserID,
	link domain.ExternalIdentity,
) error {
	err := queries.AddExternalIdentity(ctx, identitysql.AddExternalIdentityParams{
		ID: string(link.ID()), Issuer: link.Issuer(), Subject: link.Subject(),
		DisplayName: link.DisplayName(), LinkedAt: link.LinkedAt(), UserID: string(userID),
	})

	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) &&
		(sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE ||
			sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY) {
		return domain.ErrExternalIdentityConflict
	}

	if err != nil {
		return fmt.Errorf("insert external identity: %w", err)
	}

	return nil
}
