-- name: AddAuditRecord :exec
INSERT INTO identity_audit_records (
    occurred_at, request_id, actor_id, source_ip, method, action, target, result, reason
) VALUES (sqlc.arg(occurred_at), sqlc.arg(request_id), sqlc.arg(actor_id), sqlc.arg(source_ip), sqlc.arg(method), sqlc.arg(action), sqlc.arg(target), sqlc.arg(result), sqlc.arg(reason));
