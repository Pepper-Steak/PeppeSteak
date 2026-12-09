ALTER TABLE identity_users ADD COLUMN personal_invite bool NOT NULL DEFAULT false;

-- 個人宛ての招待を発行した記録から、既存の利用者の招待経路を移す。
UPDATE identity_users
SET personal_invite = true
WHERE role = 'borrower' AND (
  id IN (SELECT user_id FROM identity_invitations WHERE organization_id = '')
  OR id IN ('dev-alice', 'dev-bob')
);
