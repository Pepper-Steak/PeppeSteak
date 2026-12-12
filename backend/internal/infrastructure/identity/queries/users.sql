-- name: GetUser :one
SELECT id, display_name, role, version, personal_invite
FROM identity_users
WHERE id = sqlc.arg(id);


-- name: ListUsers :many
SELECT id, display_name, role, version, personal_invite
FROM identity_users
ORDER BY id;

-- name: AddUser :exec
INSERT INTO identity_users (id, display_name, role, version, personal_invite)
VALUES (sqlc.arg(id), sqlc.arg(display_name), sqlc.arg(role), sqlc.arg(version), sqlc.arg(personal_invite));

-- name: UpdateUser :execrows
UPDATE identity_users
SET display_name = sqlc.arg(display_name), version = version + 1
WHERE id = sqlc.arg(id) AND version = sqlc.arg(version);

-- name: ListUserSSHKeys :many
SELECT id, user_id, name, algorithm, key_data, fingerprint, created_at
FROM identity_ssh_keys
WHERE user_id = sqlc.arg(user_id)
ORDER BY created_at, id;

-- name: DeleteUserSSHKeys :exec
DELETE FROM identity_ssh_keys WHERE user_id = sqlc.arg(user_id);

-- name: AddSSHKey :exec
INSERT INTO identity_ssh_keys (id, user_id, name, algorithm, key_data, fingerprint, created_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(name), sqlc.arg(algorithm), sqlc.arg(key_data), sqlc.arg(fingerprint), sqlc.arg(created_at));

-- name: FindExternalIdentityByIssuerSubject :one
SELECT id, issuer, subject, display_name, linked_at, user_id
FROM identity_external_identities
WHERE issuer = sqlc.arg(issuer) AND subject = sqlc.arg(subject);

-- name: ListUserExternalIdentities :many
SELECT id, issuer, subject, display_name, linked_at, user_id
FROM identity_external_identities
WHERE user_id = sqlc.arg(user_id)
ORDER BY linked_at, id;

-- name: DeleteUserExternalIdentities :exec
DELETE FROM identity_external_identities WHERE user_id = sqlc.arg(user_id);

-- name: AddExternalIdentity :exec
INSERT INTO identity_external_identities (id, issuer, subject, display_name, linked_at, user_id)
VALUES (sqlc.arg(id), sqlc.arg(issuer), sqlc.arg(subject), sqlc.arg(display_name), sqlc.arg(linked_at), sqlc.arg(user_id));
