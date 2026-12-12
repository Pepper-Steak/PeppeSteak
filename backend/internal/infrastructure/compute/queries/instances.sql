-- name: ListInstancesByBorrower :many
SELECT id, name, borrower_kind, borrower_id, lending_id, template_id, size_id,
       ip_address, lifecycle, desired_state, observed_state, observed_at,
       active_operation_id, key_lookup_enabled, created_at
FROM compute_instances
WHERE borrower_kind = sqlc.arg(borrower_kind) AND borrower_id = sqlc.arg(borrower_id) AND deleted_at IS NULL
ORDER BY created_at, id;

-- name: FindInstance :one
SELECT id, name, borrower_kind, borrower_id, lending_id, template_id, size_id,
       ip_address, lifecycle, desired_state, observed_state, observed_at,
       active_operation_id, key_lookup_enabled, created_at
FROM compute_instances
WHERE id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: FindInstanceConnection :one
SELECT ip_address, lifecycle, login_user, host_key_fingerprint
FROM compute_instances
WHERE id = sqlc.arg(id) AND deleted_at IS NULL;
