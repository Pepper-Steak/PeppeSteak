package identity

import (
	"context"
	"fmt"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/invitation"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/organization"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/organizationexclusion"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent/organizationmembership"
)

// organizationTables は Client と Tx のどちらからでも組織の集約を読めるようにする。
type organizationTables struct {
	organizations *ent.OrganizationClient
	memberships   *ent.OrganizationMembershipClient
	exclusions    *ent.OrganizationExclusionClient
}

func clientTables(client *ent.Client) organizationTables {
	return organizationTables{
		organizations: client.Organization,
		memberships:   client.OrganizationMembership,
		exclusions:    client.OrganizationExclusion,
	}
}

func txTables(tx *ent.Tx) organizationTables {
	return organizationTables{
		organizations: tx.Organization,
		memberships:   tx.OrganizationMembership,
		exclusions:    tx.OrganizationExclusion,
	}
}

func (t organizationTables) find(
	ctx context.Context,
	id domain.OrganizationID,
) (domain.Organization, error) {
	row, err := t.organizations.Get(ctx, string(id))
	if ent.IsNotFound(err) {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}

	if err != nil {
		return domain.Organization{}, fmt.Errorf("get organization: %w", err)
	}

	return t.restore(ctx, row)
}

func (t organizationTables) list(ctx context.Context) ([]domain.Organization, error) {
	rows, err := t.organizations.Query().Order(ent.Asc(organization.FieldID)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}

	organizations := make([]domain.Organization, 0, len(rows))

	for _, row := range rows {
		restored, restoreErr := t.restore(ctx, row)
		if restoreErr != nil {
			return nil, restoreErr
		}

		organizations = append(organizations, restored)
	}

	return organizations, nil
}

func (t organizationTables) restore(
	ctx context.Context,
	row *ent.Organization,
) (domain.Organization, error) {
	membershipRows, err := t.memberships.Query().
		Where(organizationmembership.OrganizationIDEQ(row.ID)).
		Order(ent.Asc(organizationmembership.FieldPosition)).
		All(ctx)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("list memberships: %w", err)
	}

	exclusionRows, err := t.exclusions.Query().
		Where(organizationexclusion.OrganizationIDEQ(row.ID)).
		Order(ent.Asc(organizationexclusion.FieldID)).
		All(ctx)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("list exclusions: %w", err)
	}

	excluded := make([]domain.UserID, 0, len(exclusionRows))
	for _, exclusion := range exclusionRows {
		excluded = append(excluded, domain.UserID(exclusion.UserID))
	}

	return domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:          domain.OrganizationID(row.ID),
		Kind:        domain.OrganizationKind(row.Kind),
		Name:        row.Name,
		Purpose:     row.Purpose,
		Status:      domain.OrganizationStatus(row.Status),
		ApplicantID: domain.UserID(row.ApplicantID),
		GoogleAccounts: domain.RestoreGoogleAccounts(
			domain.GoogleAccountMode(row.GoogleMode),
			row.GoogleDomain,
		),
		WorkspaceCanCreate: row.WorkspaceCanCreate,
		GitHubOrg:          domain.RestoreGitHubOrg(row.GithubOrgID, row.GithubOrgName),
		Members:            restoreMembers(membershipRows),
		Excluded:           excluded,
		CreatedAt:          row.CreatedAt,
		Version:            row.Version,
	}), nil
}

func restoreMembers(rows []*ent.OrganizationMembership) []domain.OrganizationMember {
	order := make([]domain.UserID, 0)
	admins := map[domain.UserID]bool{}
	memberships := map[domain.UserID][]domain.Membership{}

	for _, row := range rows {
		userID := domain.UserID(row.UserID)
		if _, seen := memberships[userID]; !seen {
			order = append(order, userID)
		}

		verifiedAt := time.Time{}
		if row.VerifiedAt != nil {
			verifiedAt = *row.VerifiedAt
		}

		admins[userID] = admins[userID] || row.Admin
		memberships[userID] = append(
			memberships[userID],
			domain.RestoreMembership(domain.MembershipRoute(row.Route), verifiedAt),
		)
	}

	members := make([]domain.OrganizationMember, 0, len(order))
	for _, userID := range order {
		members = append(
			members,
			domain.RestoreOrganizationMember(userID, admins[userID], memberships[userID]),
		)
	}

	return members
}

func insertOrganization(ctx context.Context, tx *ent.Tx, value *domain.Organization) error {
	google := value.GoogleAccounts()

	_, err := tx.Organization.Create().
		SetID(string(value.ID())).
		SetKind(string(value.Kind())).
		SetName(value.Name()).
		SetPurpose(value.Purpose()).
		SetStatus(string(value.Status())).
		SetApplicantID(string(value.ApplicantID())).
		SetGoogleMode(string(google.Mode())).
		SetGoogleDomain(google.Domain()).
		SetWorkspaceCanCreate(value.WorkspaceMembersCanCreate()).
		SetGithubOrgID(value.GitHubOrg().ID()).
		SetGithubOrgName(value.GitHubOrg().Name()).
		SetCreatedAt(value.CreatedAt()).
		SetVersion(value.Version()).
		Save(ctx)
	if ent.IsConstraintError(err) {
		return domain.ErrVersionConflict
	}

	if err != nil {
		return fmt.Errorf("insert organization: %w", err)
	}

	return replaceOrganizationChildren(ctx, tx, value)
}

func saveOrganization(ctx context.Context, tx *ent.Tx, value *domain.Organization) error {
	google := value.GoogleAccounts()

	updated, err := tx.Organization.Update().
		Where(
			organization.IDEQ(string(value.ID())),
			organization.VersionEQ(value.Version()),
		).
		SetKind(string(value.Kind())).
		SetName(value.Name()).
		SetPurpose(value.Purpose()).
		SetStatus(string(value.Status())).
		SetGoogleMode(string(google.Mode())).
		SetGoogleDomain(google.Domain()).
		SetWorkspaceCanCreate(value.WorkspaceMembersCanCreate()).
		SetGithubOrgID(value.GitHubOrg().ID()).
		SetGithubOrgName(value.GitHubOrg().Name()).
		SetVersion(value.Version() + 1).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("update organization: %w", err)
	}

	if updated == 0 {
		return domain.ErrVersionConflict
	}

	return replaceOrganizationChildren(ctx, tx, value)
}

// replaceOrganizationChildren は集約の所属と除外を、保存する値に置き換える。
func replaceOrganizationChildren(
	ctx context.Context,
	tx *ent.Tx,
	value *domain.Organization,
) error {
	id := string(value.ID())

	err := deleteOrganizationChildren(ctx, tx, id)
	if err != nil {
		return err
	}

	position := 0

	for _, member := range value.Members() {
		for _, membership := range member.Memberships() {
			create := tx.OrganizationMembership.Create().
				SetID(fmt.Sprintf("%s:%s:%s", id, member.UserID(), membership.Route())).
				SetOrganizationID(id).
				SetUserID(string(member.UserID())).
				SetRoute(string(membership.Route())).
				SetAdmin(member.Admin()).
				SetPosition(position)
			if !membership.VerifiedAt().IsZero() {
				create = create.SetVerifiedAt(membership.VerifiedAt())
			}

			_, err = create.Save(ctx)
			if err != nil {
				return fmt.Errorf("insert membership: %w", err)
			}

			position++
		}
	}

	for _, userID := range value.Excluded() {
		_, err = tx.OrganizationExclusion.Create().
			SetID(fmt.Sprintf("%s:%s", id, userID)).
			SetOrganizationID(id).
			SetUserID(string(userID)).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("insert exclusion: %w", err)
		}
	}

	return nil
}

func deleteOrganizationChildren(ctx context.Context, tx *ent.Tx, id string) error {
	_, err := tx.OrganizationMembership.Delete().
		Where(organizationmembership.OrganizationIDEQ(id)).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete memberships: %w", err)
	}

	_, err = tx.OrganizationExclusion.Delete().
		Where(organizationexclusion.OrganizationIDEQ(id)).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete exclusions: %w", err)
	}

	return nil
}

func deleteOrganization(ctx context.Context, tx *ent.Tx, id domain.OrganizationID) error {
	err := deleteOrganizationChildren(ctx, tx, string(id))
	if err != nil {
		return err
	}

	err = deleteUnusedInvitations(ctx, tx, id)
	if err != nil {
		return err
	}

	_, err = tx.Organization.Delete().Where(organization.IDEQ(string(id))).Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete organization: %w", err)
	}

	return nil
}

func countUnusedInvitations(
	ctx context.Context,
	tx *ent.Tx,
	id domain.OrganizationID,
	now time.Time,
) (int, error) {
	count, err := tx.Invitation.Query().
		Where(
			invitation.OrganizationIDEQ(string(id)),
			invitation.ConsumedEQ(false),
			invitation.ExpiresAtGT(now),
		).
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count invitations: %w", err)
	}

	return count, nil
}

func deleteUnusedInvitations(ctx context.Context, tx *ent.Tx, id domain.OrganizationID) error {
	_, err := tx.Invitation.Delete().
		Where(invitation.OrganizationIDEQ(string(id)), invitation.ConsumedEQ(false)).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete invitations: %w", err)
	}

	return nil
}

// ListOrganizations は所属の判定のために、すべての組織を読む（domain.OrganizationReader）。
func (r *Repository) ListOrganizations(ctx context.Context) ([]domain.Organization, error) {
	return clientTables(r.client).list(ctx)
}

// FindOrganization は組織を読む（domain.OrganizationReader）。
func (r *Repository) FindOrganization(
	ctx context.Context,
	id domain.OrganizationID,
) (domain.Organization, error) {
	return clientTables(r.client).find(ctx, id)
}
