-- 時刻の列を UTC の固定長の文字列（2006-01-02T15:04:05.000000000Z の形、小数9桁）にそろえ、CHECK で形を守る。
-- 既存の値は time.RFC3339Nano の UTC で書かれているので、小数を9桁まで 0 で埋める。
-- SQLite は既存の列に CHECK を足せないため表を作り直す。外部キーを有効にしたまま進めるよう、
-- 受付記録を新しい Operation の表に向けて作ってから、古い受付記録、古い Operation の順に消す。

CREATE TABLE lending_lendings_fixed (
	id TEXT NOT NULL PRIMARY KEY,
	borrower_kind TEXT NOT NULL CHECK (borrower_kind IN ('user', 'organization')),
	borrower_id TEXT NOT NULL,
	expires_at TEXT NOT NULL CHECK (
		expires_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]Z'
	),
	cpu_cores INTEGER NOT NULL CHECK (cpu_cores > 0),
	memory_mib INTEGER NOT NULL CHECK (memory_mib > 0),
	storage_gib INTEGER NOT NULL CHECK (storage_gib > 0),
	instance_count INTEGER NOT NULL CHECK (instance_count > 0),
	public_name_count INTEGER NOT NULL CHECK (public_name_count >= 0),
	status TEXT NOT NULL CHECK (status IN ('active', 'paused', 'terminating', 'terminated')),
	version INTEGER NOT NULL CHECK (version >= 1)
);

INSERT INTO lending_lendings_fixed (
	id, borrower_kind, borrower_id, expires_at, cpu_cores, memory_mib,
	storage_gib, instance_count, public_name_count, status, version
)
SELECT id, borrower_kind, borrower_id, substr(expires_at, 1, 19) || '.' || substr(
		CASE WHEN substr(expires_at, 20, 1) = '.' THEN substr(expires_at, 21, length(expires_at) - 21) ELSE '' END
		|| '000000000', 1, 9) || 'Z',
	cpu_cores, memory_mib, storage_gib, instance_count, public_name_count, status, version
FROM lending_lendings;

DROP TABLE lending_lendings;

ALTER TABLE lending_lendings_fixed RENAME TO lending_lendings;

CREATE UNIQUE INDEX lending_active_borrower
	ON lending_lendings (borrower_kind, borrower_id)
	WHERE status <> 'terminated';

CREATE TABLE lending_operations_fixed (
	id TEXT NOT NULL PRIMARY KEY,
	actor_id TEXT NOT NULL,
	kind TEXT NOT NULL,
	target_id TEXT NOT NULL,
	status TEXT NOT NULL CHECK (status IN ('pending', 'running', 'succeeded', 'failed')),
	created_at TEXT NOT NULL CHECK (
		created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]Z'
	)
);

INSERT INTO lending_operations_fixed (id, actor_id, kind, target_id, status, created_at)
SELECT id, actor_id, kind, target_id, status, substr(created_at, 1, 19) || '.' || substr(
		CASE WHEN substr(created_at, 20, 1) = '.' THEN substr(created_at, 21, length(created_at) - 21) ELSE '' END
		|| '000000000', 1, 9) || 'Z'
FROM lending_operations;

CREATE TABLE lending_operation_receipts_fixed (
	actor_id TEXT NOT NULL,
	idempotency_key TEXT NOT NULL,
	operation_id TEXT NOT NULL UNIQUE REFERENCES lending_operations_fixed (id),
	kind TEXT NOT NULL,
	target_id TEXT NOT NULL,
	status TEXT NOT NULL,
	created_at TEXT NOT NULL CHECK (
		created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]Z'
	),
	request_identity TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (actor_id, idempotency_key)
);

INSERT INTO lending_operation_receipts_fixed (
	actor_id, idempotency_key, operation_id, kind, target_id, status, created_at, request_identity
)
SELECT actor_id, idempotency_key, operation_id, kind, target_id, status,
	substr(created_at, 1, 19) || '.' || substr(
		CASE WHEN substr(created_at, 20, 1) = '.' THEN substr(created_at, 21, length(created_at) - 21) ELSE '' END
		|| '000000000', 1, 9) || 'Z', request_identity
FROM lending_operation_receipts;

DROP TABLE lending_operation_receipts;

DROP TABLE lending_operations;

ALTER TABLE lending_operations_fixed RENAME TO lending_operations;

ALTER TABLE lending_operation_receipts_fixed RENAME TO lending_operation_receipts;

CREATE INDEX lending_pending_operations
	ON lending_operations (target_id, status)
	WHERE status IN ('pending', 'running');
