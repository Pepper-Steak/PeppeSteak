package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	identitysql "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/sqlc"
)

type organizationTables struct {
	queries *identitysql.Queries
}

func queryTables(queries *identitysql.Queries) organizationTables {
	return organizationTables{queries: queries}
}

func (t organizationTables) find(
	ctx context.Context,
	id domain.OrganizationID,
) (domain.Organization, error) {
	row, err := t.queries.GetOrganization(ctx, string(id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}

	if err != nil {
		return domain.Organization{}, fmt.Errorf("get organization: %w", err)
	}

	record := organizationRecordFromSQL(&row)

	return t.restore(ctx, &record)
}

func (t organizationTables) list(ctx context.Context) ([]domain.Organization, error) {
	rows, err := t.queries.ListOrganizations(ctx)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}

	organizations := make([]domain.Organization, 0, len(rows))
	for i := range rows {
		record := organizationRecordFromSQL(&rows[i])

		organization, restoreErr := t.restore(ctx, &record)
		if restoreErr != nil {
			return nil, restoreErr
		}

		organizations = append(organizations, organization)
	}

	return organizations, nil
}

func (t organizationTables) restore(
	ctx context.Context,
	record *organizationRecord,
) (domain.Organization, error) {
	membershipRows, err := t.queries.ListOrganizationMemberships(ctx, record.id)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("list memberships: %w", err)
	}

	exclusionRows, err := t.queries.ListOrganizationExclusions(ctx, record.id)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("list exclusions: %w", err)
	}

	memberships := make([]membershipRecord, 0, len(membershipRows))
	for i := range membershipRows {
		memberships = append(memberships, membershipRecordFromSQL(&membershipRows[i]))
	}

	excluded := make([]domain.UserID, 0, len(exclusionRows))
	for _, row := range exclusionRows {
		excluded = append(excluded, domain.UserID(row.UserID))
	}

	return restoreOrganization(record, memberships, excluded), nil
}

type organizationRecord struct {
	id, kind, name, purpose, status, applicantID string
	googleMode, googleDomain                     string
	workspaceCanCreate                           bool
	githubOrgID, githubOrgName                   string
	createdAt                                    time.Time
	version                                      int64
}

func organizationRecordFromSQL(row *identitysql.IdentityOrganization) organizationRecord {
	return organizationRecord{
		id: row.ID, kind: row.Kind, name: row.Name, purpose: row.Purpose,
		status: row.Status, applicantID: row.ApplicantID,
		googleMode: row.GoogleMode, googleDomain: row.GoogleDomain,
		workspaceCanCreate: row.WorkspaceCanCreate,
		githubOrgID:        row.GithubOrgID, githubOrgName: row.GithubOrgName,
		createdAt: row.CreatedAt, version: row.Version,
	}
}

type membershipRecord struct {
	userID     domain.UserID
	route      domain.MembershipRoute
	admin      bool
	verifiedAt time.Time
}

func membershipRecordFromSQL(row *identitysql.IdentityOrganizationMembership) membershipRecord {
	return membershipRecord{
		userID: domain.UserID(row.UserID), route: domain.MembershipRoute(row.Route),
		admin: row.Admin, verifiedAt: row.VerifiedAt.Time,
	}
}

func restoreOrganization(
	record *organizationRecord,
	membershipRows []membershipRecord,
	excluded []domain.UserID,
) domain.Organization {
	google := domain.RestoreGoogleAccounts(
		domain.GoogleAccountMode(record.googleMode), record.googleDomain,
	)
	githubOrg := domain.RestoreGitHubOrg(record.githubOrgID, record.githubOrgName)

	return domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:                 domain.OrganizationID(record.id),
		Kind:               domain.OrganizationKind(record.kind),
		Name:               record.name,
		Purpose:            record.purpose,
		Status:             domain.OrganizationStatus(record.status),
		ApplicantID:        domain.UserID(record.applicantID),
		GoogleAccounts:     google,
		WorkspaceCanCreate: record.workspaceCanCreate,
		GitHubOrg:          githubOrg,
		Members:            restoreMembers(membershipRows),
		Excluded:           excluded,
		CreatedAt:          record.createdAt,
		Version:            int(record.version),
	})
}

func restoreMembers(rows []membershipRecord) []domain.OrganizationMember {
	order := make([]domain.UserID, 0)
	admins := map[domain.UserID]bool{}
	memberships := map[domain.UserID][]domain.Membership{}

	for _, row := range rows {
		if _, seen := memberships[row.userID]; !seen {
			order = append(order, row.userID)
		}

		admins[row.userID] = admins[row.userID] || row.admin
		memberships[row.userID] = append(
			memberships[row.userID], domain.RestoreMembership(row.route, row.verifiedAt),
		)
	}

	members := make([]domain.OrganizationMember, 0, len(order))
	for _, userID := range order {
		members = append(members, domain.RestoreOrganizationMember(
			userID, admins[userID], memberships[userID],
		))
	}

	return members
}

func insertOrganization(
	ctx context.Context,
	queries *identitysql.Queries,
	value *domain.Organization,
) error {
	google := value.GoogleAccounts()
	githubOrg := value.GitHubOrg()

	err := queries.AddOrganization(ctx, identitysql.AddOrganizationParams{
		ID: string(
			value.ID(),
		),
		Kind:               string(value.Kind()),
		Name:               value.Name(),
		Purpose:            value.Purpose(),
		Status:             string(value.Status()),
		ApplicantID:        string(value.ApplicantID()),
		GoogleMode:         string(google.Mode()),
		GoogleDomain:       google.Domain(),
		WorkspaceCanCreate: value.WorkspaceMembersCanCreate(),
		GithubOrgID:        githubOrg.ID(),
		GithubOrgName:      githubOrg.Name(),
		CreatedAt:          value.CreatedAt(),
		Version:            int64(value.Version()),
	})
	if isIdentityConstraintError(err) {
		return domain.ErrVersionConflict
	}

	if err != nil {
		return fmt.Errorf("insert organization: %w", err)
	}

	return replaceOrganizationChildren(ctx, queries, value)
}

func saveOrganization(
	ctx context.Context,
	queries *identitysql.Queries,
	value *domain.Organization,
) error {
	google := value.GoogleAccounts()
	githubOrg := value.GitHubOrg()

	updated, err := queries.UpdateOrganization(ctx, identitysql.UpdateOrganizationParams{
		Kind: string(value.Kind()), Name: value.Name(), Purpose: value.Purpose(),
		Status: string(value.Status()), GoogleMode: string(google.Mode()),
		GoogleDomain: google.Domain(), WorkspaceCanCreate: value.WorkspaceMembersCanCreate(),
		GithubOrgID: githubOrg.ID(), GithubOrgName: githubOrg.Name(),
		ID: string(value.ID()), Version: int64(value.Version()),
	})
	if err != nil {
		return fmt.Errorf("update organization: %w", err)
	}

	if updated == 0 {
		return domain.ErrVersionConflict
	}

	return replaceOrganizationChildren(ctx, queries, value)
}

func replaceOrganizationChildren(
	ctx context.Context,
	queries *identitysql.Queries,
	value *domain.Organization,
) error {
	id := string(value.ID())

	err := queries.DeleteOrganizationMemberships(ctx, id)
	if err != nil {
		return fmt.Errorf("delete memberships: %w", err)
	}

	err = queries.DeleteOrganizationExclusions(ctx, id)
	if err != nil {
		return fmt.Errorf("delete exclusions: %w", err)
	}

	position := 0

	for _, member := range value.Members() {
		for _, membership := range member.Memberships() {
			var verifiedAt sql.NullTime
			if !membership.VerifiedAt().IsZero() {
				verifiedAt = sql.NullTime{Time: membership.VerifiedAt(), Valid: true}
			}

			err = queries.AddOrganizationMembership(
				ctx,
				identitysql.AddOrganizationMembershipParams{
					ID: fmt.Sprintf(
						"%s:%s:%s",
						id,
						member.UserID(),
						membership.Route(),
					),
					OrganizationID: id,
					UserID:         string(member.UserID()),
					Route:          string(membership.Route()),
					Admin:          member.Admin(),
					VerifiedAt:     verifiedAt,
					Position:       int64(position),
				},
			)
			if err != nil {
				return fmt.Errorf("insert membership: %w", err)
			}

			position++
		}
	}

	for _, userID := range value.Excluded() {
		err = queries.AddOrganizationExclusion(ctx, identitysql.AddOrganizationExclusionParams{
			ID: fmt.Sprintf("%s:%s", id, userID), OrganizationID: id, UserID: string(userID),
		})
		if err != nil {
			return fmt.Errorf("insert exclusion: %w", err)
		}
	}

	return nil
}

func deleteOrganization(
	ctx context.Context,
	queries *identitysql.Queries,
	id domain.OrganizationID,
) error {
	err := queries.DeleteOrganizationMemberships(ctx, string(id))
	if err != nil {
		return fmt.Errorf("delete memberships: %w", err)
	}

	err = queries.DeleteOrganizationExclusions(ctx, string(id))
	if err != nil {
		return fmt.Errorf("delete exclusions: %w", err)
	}

	err = deleteUnusedInvitations(ctx, queries, id)
	if err != nil {
		return err
	}

	err = queries.DeleteOrganization(ctx, string(id))
	if err != nil {
		return fmt.Errorf("delete organization: %w", err)
	}

	return nil
}

func unusedInvitationIDs(
	ctx context.Context,
	queries *identitysql.Queries,
	id domain.OrganizationID,
	now time.Time,
) ([]string, error) {
	rows, err := queries.ListUnusedOrganizationInvitationIDs(ctx,
		identitysql.ListUnusedOrganizationInvitationIDsParams{
			OrganizationID: string(id), Now: now,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list unused invitations: %w", err)
	}

	return rows, nil
}

func deleteUnusedInvitations(
	ctx context.Context,
	queries *identitysql.Queries,
	id domain.OrganizationID,
) error {
	err := queries.DeleteUnusedOrganizationInvitations(ctx, string(id))
	if err != nil {
		return fmt.Errorf("delete invitations: %w", err)
	}

	return nil
}

func (t organizationTables) listForUser(
	ctx context.Context,
	id domain.UserID,
) ([]domain.UserMembership, error) {
	membershipRows, err := t.queries.ListUserOrganizationMemberships(ctx, string(id))
	if err != nil {
		return nil, fmt.Errorf("list user memberships: %w", err)
	}

	if len(membershipRows) == 0 {
		return nil, nil
	}

	byOrganization := make(map[string][]membershipRecord)

	for i := range membershipRows {
		row := &membershipRows[i]

		organizationID := row.OrganizationID
		membership := membershipRecordFromSQL(row)

		byOrganization[organizationID] = append(byOrganization[organizationID], membership)
	}

	rows, err := t.queries.ListOrganizationsForUser(ctx, string(id))
	if err != nil {
		return nil, fmt.Errorf("list user organizations: %w", err)
	}

	organizations := make([]domain.Organization, 0, len(rows))
	for i := range rows {
		record := organizationRecordFromSQL(&rows[i])

		organizations = append(
			organizations,
			restoreOrganization(&record, byOrganization[record.id], nil),
		)
	}

	return domain.UserMemberships(id, organizations), nil
}

// ListOrganizationsForUser は利用者本人の所属を読み取り専用の値で返す。
func (r *Repository) ListOrganizationsForUser(
	ctx context.Context,
	id domain.UserID,
) ([]domain.UserMembership, error) {
	var memberships []domain.UserMembership

	err := r.inTx(ctx, func(queries *identitysql.Queries) error {
		var queryErr error

		memberships, queryErr = queryTables(queries).listForUser(ctx, id)

		return queryErr
	})

	return memberships, err
}

// FindOrganization は組織を読む（domain.OrganizationReader）。
func (r *Repository) FindOrganization(
	ctx context.Context,
	id domain.OrganizationID,
) (domain.Organization, error) {
	return queryTables(identitysql.New(r.db)).find(ctx, id)
}
