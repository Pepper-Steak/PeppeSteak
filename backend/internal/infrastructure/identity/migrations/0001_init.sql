-- Generated from the Ent schema (ent/schema). Never edit after it has been applied;
-- add 0002_*.sql for the next change. TestMigrationsMatchEntSchema detects drift.
CREATE TABLE `identity_ssh_keys` (`id` text NOT NULL, `user_id` text NOT NULL, `name` text NOT NULL, `algorithm` text NOT NULL, `key_data` blob NOT NULL, `fingerprint` text NOT NULL, `created_at` datetime NOT NULL, PRIMARY KEY (`id`));
CREATE UNIQUE INDEX `sshkey_fingerprint` ON `identity_ssh_keys` (`fingerprint`);
CREATE INDEX `sshkey_user_id` ON `identity_ssh_keys` (`user_id`);
CREATE TABLE `identity_users` (`id` text NOT NULL, `display_name` text NOT NULL, `role` text NOT NULL, `version` integer NOT NULL DEFAULT (1), PRIMARY KEY (`id`));
