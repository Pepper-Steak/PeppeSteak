-- name: ListLendings :many
SELECT id, borrower_kind, borrower_id, expires_at, cpu_cores, memory_mib,
       storage_gib, instance_count, public_name_count, status, version
FROM lending_lendings
ORDER BY id;

-- name: FindLending :one
SELECT id, borrower_kind, borrower_id, expires_at, cpu_cores, memory_mib,
       storage_gib, instance_count, public_name_count, status, version
FROM lending_lendings
WHERE id = sqlc.arg(id);

-- name: AddLending :exec
INSERT INTO lending_lendings (
    id, borrower_kind, borrower_id, expires_at, cpu_cores, memory_mib,
    storage_gib, instance_count, public_name_count, status, version
) VALUES (sqlc.arg(id), sqlc.arg(borrower_kind), sqlc.arg(borrower_id), sqlc.arg(expires_at), sqlc.arg(cpu_cores), sqlc.arg(memory_mib), sqlc.arg(storage_gib), sqlc.arg(instance_count), sqlc.arg(public_name_count), sqlc.arg(status), sqlc.arg(version));

-- name: UpdateLending :execrows
UPDATE lending_lendings SET
    borrower_kind = sqlc.arg(borrower_kind), borrower_id = sqlc.arg(borrower_id),
    expires_at = sqlc.arg(expires_at), cpu_cores = sqlc.arg(cpu_cores),
    memory_mib = sqlc.arg(memory_mib), storage_gib = sqlc.arg(storage_gib),
    instance_count = sqlc.arg(instance_count), public_name_count = sqlc.arg(public_name_count),
    status = sqlc.arg(status), version = version + 1
WHERE id = sqlc.arg(id) AND version = sqlc.arg(version);

-- name: LendingExists :one
SELECT EXISTS (SELECT 1 FROM lending_lendings WHERE id = sqlc.arg(id)) AS found;

-- name: HasOpenLendingForBorrower :one
SELECT EXISTS (
    SELECT 1 FROM lending_lendings
    WHERE borrower_kind = sqlc.arg(borrower_kind)
      AND borrower_id = sqlc.arg(borrower_id) AND status <> 'terminated'
) AS found;
