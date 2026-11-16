DROP TRIGGER `identity_audit_records_no_update`;
DROP TRIGGER `identity_audit_records_no_delete`;

-- Normalize timestamps written with time.Time.String before using SQLite date functions.
-- The slice keeps the optional fractional part intact and all audit events are recorded in UTC.
UPDATE `identity_audit_records`
SET `occurred_at` = substr(`occurred_at`, 1, 10) || 'T' ||
  substr(`occurred_at`, 12, instr(`occurred_at`, ' +0000 UTC') - 12) || 'Z'
WHERE instr(`occurred_at`, ' +0000 UTC') > 0;

CREATE TRIGGER `identity_audit_records_no_update` BEFORE UPDATE ON `identity_audit_records`
BEGIN SELECT RAISE(ABORT, 'identity audit records are append only'); END;
CREATE TRIGGER `identity_audit_records_no_delete` BEFORE DELETE ON `identity_audit_records`
WHEN julianday(OLD.occurred_at) IS NULL
  OR julianday(OLD.occurred_at) > julianday('now', '-1 year')
BEGIN SELECT RAISE(ABORT, 'identity audit records are retained for one year'); END;
