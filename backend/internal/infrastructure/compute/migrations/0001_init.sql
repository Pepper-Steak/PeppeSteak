-- 時刻の列は UTC の固定長の文字列（2006-01-02T15:04:05.000000000Z の形、小数9桁）で保存する。
-- 文字の順と時刻の順を一致させ、created_at の ORDER BY を作成順にするため、CHECK で形を守る。
CREATE TABLE compute_instances (
	id TEXT NOT NULL PRIMARY KEY,
	name TEXT NOT NULL,
	borrower_kind TEXT NOT NULL CHECK (borrower_kind IN ('user', 'organization')),
	borrower_id TEXT NOT NULL,
	lending_id TEXT NOT NULL,
	template_id TEXT NOT NULL,
	size_id TEXT NOT NULL,
	host_id TEXT NOT NULL DEFAULT '',
	ip_address TEXT NOT NULL DEFAULT '',
	vmid INTEGER,
	lifecycle TEXT NOT NULL CHECK (
		lifecycle IN ('creating', 'awaiting_first_boot', 'ready', 'deleting')
	),
	desired_state TEXT NOT NULL CHECK (desired_state IN ('running', 'stopped')),
	observed_state TEXT NOT NULL CHECK (observed_state IN ('running', 'stopped', 'unknown')),
	observed_at TEXT CHECK (
		observed_at IS NULL OR observed_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]Z'
	),
	active_operation_id TEXT NOT NULL DEFAULT '',
	key_lookup_enabled INTEGER NOT NULL CHECK (key_lookup_enabled IN (0, 1)),
	login_user TEXT NOT NULL DEFAULT '',
	host_key_fingerprint TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL CHECK (
		created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]Z'
	),
	deleted_at TEXT CHECK (
		deleted_at IS NULL OR deleted_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]Z'
	),
	version INTEGER NOT NULL CHECK (version >= 1)
);

CREATE INDEX compute_instances_borrower
	ON compute_instances (borrower_kind, borrower_id, created_at)
	WHERE deleted_at IS NULL;
