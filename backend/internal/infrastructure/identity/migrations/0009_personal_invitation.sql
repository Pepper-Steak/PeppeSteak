ALTER TABLE identity_users ADD COLUMN personal_invite bool NOT NULL DEFAULT false;

-- 組織が導入される前の招待だけが、旧 DB で個人登録の経路を裏づける。
-- 以降の個人宛てリンクは外部 ID 追加用と区別できないため、資格の根拠にしない。
UPDATE identity_users
SET personal_invite = true
WHERE role = 'borrower' AND (
  id IN ('dev-alice', 'dev-bob')
  OR EXISTS (
    SELECT 1 FROM identity_invitations AS invitation
    JOIN schema_migrations AS organization_migration
      ON organization_migration.scope = 'identity'
      AND organization_migration.name = '0008_organizations.sql'
    WHERE invitation.user_id = identity_users.id
      AND invitation.organization_id = ''
      AND julianday(invitation.expires_at, '-72 hours') < julianday(organization_migration.applied_at)
  )
);
