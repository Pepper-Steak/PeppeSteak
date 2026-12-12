-- name: GetOrganization :one
SELECT id, kind, name, purpose, status, applicant_id, google_mode, google_domain,
       workspace_can_create, github_org_id, github_org_name, created_at, version
FROM identity_organizations
WHERE id = sqlc.arg(id);

-- name: ListOrganizations :many
SELECT id, kind, name, purpose, status, applicant_id, google_mode, google_domain,
       workspace_can_create, github_org_id, github_org_name, created_at, version
FROM identity_organizations
ORDER BY id;

-- name: ListOrganizationsForUser :many
SELECT identity_organizations.id, identity_organizations.kind, identity_organizations.name,
       identity_organizations.purpose, identity_organizations.status,
       identity_organizations.applicant_id, identity_organizations.google_mode,
       identity_organizations.google_domain, identity_organizations.workspace_can_create,
       identity_organizations.github_org_id, identity_organizations.github_org_name,
       identity_organizations.created_at, identity_organizations.version
FROM identity_organizations
WHERE identity_organizations.id IN (
    SELECT organization_id FROM identity_organization_memberships
    WHERE user_id = sqlc.arg(user_id)
)
ORDER BY identity_organizations.id;

-- name: HasPendingOrganizationApplication :one
SELECT EXISTS (
    SELECT 1 FROM identity_organizations
    WHERE applicant_id = sqlc.arg(applicant_id) AND status = 'pending'
) AS found;

-- name: ListOrganizationMemberships :many
SELECT id, organization_id, user_id, route, admin, verified_at, position
FROM identity_organization_memberships
WHERE organization_id = sqlc.arg(organization_id)
ORDER BY position;

-- name: ListOrganizationExclusions :many
SELECT id, organization_id, user_id
FROM identity_organization_exclusions
WHERE organization_id = sqlc.arg(organization_id)
ORDER BY id;

-- name: ListUserOrganizationMemberships :many
SELECT id, organization_id, user_id, route, admin, verified_at, position
FROM identity_organization_memberships
WHERE user_id = sqlc.arg(user_id)
ORDER BY position;

-- name: AddOrganization :exec
INSERT INTO identity_organizations (
    id, kind, name, purpose, status, applicant_id, google_mode, google_domain,
    workspace_can_create, github_org_id, github_org_name, created_at, version
) VALUES (sqlc.arg(id), sqlc.arg(kind), sqlc.arg(name), sqlc.arg(purpose), sqlc.arg(status), sqlc.arg(applicant_id), sqlc.arg(google_mode), sqlc.arg(google_domain), sqlc.arg(workspace_can_create), sqlc.arg(github_org_id), sqlc.arg(github_org_name), sqlc.arg(created_at), sqlc.arg(version));

-- name: UpdateOrganization :execrows
UPDATE identity_organizations
SET kind = sqlc.arg(kind), name = sqlc.arg(name), purpose = sqlc.arg(purpose),
    status = sqlc.arg(status), google_mode = sqlc.arg(google_mode), google_domain = sqlc.arg(google_domain),
    workspace_can_create = sqlc.arg(workspace_can_create), github_org_id = sqlc.arg(github_org_id),
    github_org_name = sqlc.arg(github_org_name), version = version + 1
WHERE id = sqlc.arg(id) AND version = sqlc.arg(version);

-- name: DeleteOrganizationMemberships :exec
DELETE FROM identity_organization_memberships WHERE organization_id = sqlc.arg(organization_id);

-- name: DeleteOrganizationExclusions :exec
DELETE FROM identity_organization_exclusions WHERE organization_id = sqlc.arg(organization_id);

-- name: AddOrganizationMembership :exec
INSERT INTO identity_organization_memberships (
    id, organization_id, user_id, route, admin, verified_at, position
) VALUES (sqlc.arg(id), sqlc.arg(organization_id), sqlc.arg(user_id), sqlc.arg(route), sqlc.arg(admin), sqlc.narg(verified_at), sqlc.arg(position));

-- name: AddOrganizationExclusion :exec
INSERT INTO identity_organization_exclusions (id, organization_id, user_id)
VALUES (sqlc.arg(id), sqlc.arg(organization_id), sqlc.arg(user_id));

-- name: DeleteOrganization :exec
DELETE FROM identity_organizations WHERE id = sqlc.arg(id);
