-- Preserve the HTTP method alongside the audit event; non-HTTP events use an empty value.
ALTER TABLE `identity_audit_records` ADD COLUMN `method` text NOT NULL DEFAULT ('');
