DROP TRIGGER `identity_audit_records_no_delete`;
CREATE TRIGGER `identity_audit_records_no_delete` BEFORE DELETE ON `identity_audit_records`
WHEN julianday(substr(OLD.occurred_at, 1, 23)) IS NULL
  OR OLD.occurred_at > (strftime('%Y-%m-%dT%H:%M:%f', 'now', '-1 year', '-0.001 seconds') || '000Z')
BEGIN SELECT RAISE(ABORT, 'identity audit records are retained for one year'); END;
