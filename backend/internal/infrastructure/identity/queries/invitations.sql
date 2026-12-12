-- name: FindInvitationByDigest :one
SELECT id, user_id, organization_id, digest, expires_at, consumed
FROM identity_invitations
WHERE digest = sqlc.arg(digest);

-- name: AddInvitation :exec
INSERT INTO identity_invitations (id, user_id, organization_id, digest, expires_at, consumed)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(organization_id), sqlc.arg(digest), sqlc.arg(expires_at), sqlc.arg(consumed));

-- name: ConsumeInvitation :execrows
UPDATE identity_invitations
SET consumed = true
WHERE id = sqlc.arg(id) AND digest = sqlc.arg(digest) AND consumed = false;

-- name: ListUnusedOrganizationInvitationIDs :many
SELECT id FROM identity_invitations
WHERE organization_id = sqlc.arg(organization_id) AND consumed = false
  AND expires_at > sqlc.arg(now)
ORDER BY id;

-- name: DeleteUnusedOrganizationInvitations :exec
DELETE FROM identity_invitations
WHERE organization_id = sqlc.arg(organization_id) AND consumed = false;
