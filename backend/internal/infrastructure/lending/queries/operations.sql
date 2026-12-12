-- name: FindOperationReceipt :one
SELECT actor_id, idempotency_key, operation_id, kind, target_id, status,
       created_at, request_identity
FROM lending_operation_receipts
WHERE actor_id = sqlc.arg(actor_id) AND idempotency_key = sqlc.arg(idempotency_key);

-- name: FindOperation :one
SELECT id, actor_id, kind, target_id, status, created_at
FROM lending_operations
WHERE id = sqlc.arg(id);

-- name: HasUnfinishedOperation :one
SELECT EXISTS (
    SELECT 1 FROM lending_operations
    WHERE target_id = sqlc.arg(target_id) AND status IN ('pending', 'running')
) AS found;

-- name: AddOperation :exec
INSERT INTO lending_operations (id, actor_id, kind, target_id, status, created_at)
VALUES (sqlc.arg(id), sqlc.arg(actor_id), sqlc.arg(kind), sqlc.arg(target_id), sqlc.arg(status), sqlc.arg(created_at));

-- name: AddOperationReceipt :exec
INSERT INTO lending_operation_receipts (
    actor_id, idempotency_key, operation_id, kind, target_id, status, created_at, request_identity
) VALUES (sqlc.arg(actor_id), sqlc.arg(idempotency_key), sqlc.arg(operation_id), sqlc.arg(kind), sqlc.arg(target_id), sqlc.arg(status), sqlc.arg(created_at), sqlc.arg(request_identity));
