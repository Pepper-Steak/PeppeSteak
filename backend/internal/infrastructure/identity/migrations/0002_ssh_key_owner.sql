CREATE TABLE `new_identity_ssh_keys` (`id` text NOT NULL, `name` text NOT NULL, `algorithm` text NOT NULL, `key_data` blob NOT NULL, `fingerprint` text NOT NULL, `created_at` datetime NOT NULL, `user_id` text NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `identity_ssh_keys_identity_users_ssh_keys` FOREIGN KEY (`user_id`) REFERENCES `identity_users` (`id`) ON DELETE NO ACTION);
INSERT INTO `new_identity_ssh_keys` (`id`, `name`, `algorithm`, `key_data`, `fingerprint`, `created_at`, `user_id`) SELECT `id`, `name`, `algorithm`, `key_data`, `fingerprint`, `created_at`, `user_id` FROM `identity_ssh_keys`;
DROP TABLE `identity_ssh_keys`;
ALTER TABLE `new_identity_ssh_keys` RENAME TO `identity_ssh_keys`;
CREATE UNIQUE INDEX `sshkey_fingerprint` ON `identity_ssh_keys` (`fingerprint`);
CREATE INDEX `sshkey_user_id` ON `identity_ssh_keys` (`user_id`);
