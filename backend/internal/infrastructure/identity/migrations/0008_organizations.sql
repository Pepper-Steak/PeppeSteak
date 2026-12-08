CREATE TABLE `identity_organizations` (`id` text NOT NULL, `kind` text NOT NULL, `name` text NOT NULL, `purpose` text NOT NULL DEFAULT (''), `status` text NOT NULL, `applicant_id` text NOT NULL DEFAULT (''), `google_mode` text NOT NULL DEFAULT (''), `google_domain` text NOT NULL DEFAULT (''), `workspace_can_create` bool NOT NULL DEFAULT (false), `github_org_id` text NOT NULL DEFAULT (''), `github_org_name` text NOT NULL DEFAULT (''), `created_at` datetime NOT NULL, `version` integer NOT NULL DEFAULT (1), PRIMARY KEY (`id`));
CREATE INDEX `organization_applicant_id` ON `identity_organizations` (`applicant_id`);
CREATE INDEX `organization_github_org_id` ON `identity_organizations` (`github_org_id`);
CREATE TABLE `identity_organization_exclusions` (`id` text NOT NULL, `organization_id` text NOT NULL, `user_id` text NOT NULL, PRIMARY KEY (`id`));
CREATE UNIQUE INDEX `organizationexclusion_organization_id_user_id` ON `identity_organization_exclusions` (`organization_id`, `user_id`);
CREATE TABLE `identity_organization_memberships` (`id` text NOT NULL, `organization_id` text NOT NULL, `user_id` text NOT NULL, `route` text NOT NULL, `admin` bool NOT NULL DEFAULT (false), `verified_at` datetime NULL, `position` integer NOT NULL, PRIMARY KEY (`id`));
CREATE UNIQUE INDEX `organizationmembership_organization_id_user_id_route` ON `identity_organization_memberships` (`organization_id`, `user_id`, `route`);
CREATE INDEX `organizationmembership_user_id` ON `identity_organization_memberships` (`user_id`);
