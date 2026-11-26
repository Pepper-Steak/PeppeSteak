CREATE TABLE lending_lendings (
	id TEXT NOT NULL PRIMARY KEY,
	borrower_kind TEXT NOT NULL CHECK (borrower_kind IN ('user', 'organization')),
	borrower_id TEXT NOT NULL,
	expires_at TEXT NOT NULL,
	cpu_cores INTEGER NOT NULL CHECK (cpu_cores > 0),
	memory_mib INTEGER NOT NULL CHECK (memory_mib > 0),
	storage_gib INTEGER NOT NULL CHECK (storage_gib > 0),
	instance_count INTEGER NOT NULL CHECK (instance_count > 0),
	public_name_count INTEGER NOT NULL CHECK (public_name_count >= 0),
	status TEXT NOT NULL CHECK (status IN ('active', 'paused', 'terminating', 'terminated')),
	version INTEGER NOT NULL CHECK (version >= 1)
);

CREATE UNIQUE INDEX lending_active_borrower
	ON lending_lendings (borrower_kind, borrower_id)
	WHERE status <> 'terminated';

CREATE TABLE lending_operations (
	id TEXT NOT NULL PRIMARY KEY,
	actor_id TEXT NOT NULL,
	kind TEXT NOT NULL,
	target_id TEXT NOT NULL,
	status TEXT NOT NULL CHECK (status IN ('pending', 'running', 'succeeded', 'failed')),
	created_at TEXT NOT NULL
);

CREATE INDEX lending_pending_operations
	ON lending_operations (target_id, status)
	WHERE status IN ('pending', 'running');

CREATE TABLE lending_operation_receipts (
	actor_id TEXT NOT NULL,
	idempotency_key TEXT NOT NULL,
	operation_id TEXT NOT NULL UNIQUE REFERENCES lending_operations (id),
	kind TEXT NOT NULL,
	target_id TEXT NOT NULL,
	status TEXT NOT NULL,
	created_at TEXT NOT NULL,
	PRIMARY KEY (actor_id, idempotency_key)
);
