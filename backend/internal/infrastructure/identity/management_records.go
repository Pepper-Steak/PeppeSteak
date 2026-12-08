package identity

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/externalidentity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/invitation"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func findInvitation(ctx context.Context, tx *ent.Tx, digest string) (domain.Invitation, error) {
	row, err := tx.Invitation.Query().Where(invitation.DigestEQ(digest)).Only(ctx)
	if ent.IsNotFound(err) {
		return domain.Invitation{}, domain.ErrInvitationNotFound
	}

	if err != nil {
		return domain.Invitation{}, fmt.Errorf("find invitation: %w", err)
	}

	return domain.RestoreInvitation(domain.InvitationID(row.ID), domain.UserID(row.UserID),
		domain.OrganizationID(row.OrganizationID), row.Digest, row.ExpiresAt, row.Consumed)
}

func insertInvitation(ctx context.Context, tx *ent.Tx, value domain.Invitation) error {
	_, err := tx.Invitation.Create().SetID(string(value.ID())).SetUserID(string(value.UserID())).
		SetOrganizationID(string(value.OrganizationID())).SetDigest(value.Digest()).
		SetExpiresAt(value.ExpiresAt()).SetConsumed(value.Consumed()).Save(ctx)
	if err != nil {
		return fmt.Errorf("insert invitation: %w", err)
	}

	return nil
}

func loadExternalIdentities(
	ctx context.Context,
	tx *ent.Tx,
	userID domain.UserID,
) ([]domain.ExternalIdentity, error) {
	rows, err := tx.ExternalIdentity.Query().Where(externalidentity.UserIDEQ(string(userID))).
		Order(ent.Asc(externalidentity.FieldLinkedAt), ent.Asc(externalidentity.FieldID)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list external identities: %w", err)
	}

	links := make([]domain.ExternalIdentity, 0, len(rows))
	for _, row := range rows {
		link, err := domain.NewExternalIdentity(
			domain.ExternalIdentityID(row.ID),
			row.Issuer,
			row.Subject,
			row.DisplayName,
			row.LinkedAt,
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
	tx *ent.Tx,
	userID domain.UserID,
	link domain.ExternalIdentity,
) error {
	_, err := tx.ExternalIdentity.Create().SetID(string(link.ID())).SetUserID(string(userID)).
		SetIssuer(link.Issuer()).SetSubject(link.Subject()).SetDisplayName(link.DisplayName()).
		SetLinkedAt(link.LinkedAt()).Save(ctx)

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
