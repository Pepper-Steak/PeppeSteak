CREATE TABLE `identity_external_identities` (`id` text NOT NULL, `issuer` text NOT NULL, `subject` text NOT NULL, `display_name` text NOT NULL, `linked_at` datetime NOT NULL, `user_id` text NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `identity_external_identities_identity_users_external_identities` FOREIGN KEY (`user_id`) REFERENCES `identity_users` (`id`) ON DELETE NO ACTION);
CREATE UNIQUE INDEX `externalidentity_issuer_subject` ON `identity_external_identities` (`issuer`, `subject`);
CREATE INDEX `externalidentity_user_id` ON `identity_external_identities` (`user_id`);
CREATE TABLE `identity_invitations` (`id` text NOT NULL, `organization_id` text NOT NULL DEFAULT (''), `digest` text NOT NULL, `expires_at` datetime NOT NULL, `consumed` bool NOT NULL DEFAULT (false), `user_id` text NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `identity_invitations_identity_users_invitations` FOREIGN KEY (`user_id`) REFERENCES `identity_users` (`id`) ON DELETE NO ACTION);
CREATE UNIQUE INDEX `invitation_digest` ON `identity_invitations` (`digest`);
CREATE INDEX `invitation_user_id` ON `identity_invitations` (`user_id`);
