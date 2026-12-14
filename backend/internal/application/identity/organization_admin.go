package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// AdminListOrganizations は貸し手に、承認を待つ申請を含むすべての組織を返す。
func (s *OrganizationAdminService) AdminListOrganizations(
	ctx context.Context,
	caller appactor.Principal,
) ([]OrganizationView, error) {
	views := make([]OrganizationView, 0)
	err := s.organizationTransact(ctx, caller, "organization.admin.list", "organizations",
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			err := requireOrganizationLender(actor)
			if err != nil {
				return err
			}

			organizations, err := tx.ListOrganizations(ctx)
			if err != nil {
				return err
			}

			views = make([]OrganizationView, 0, len(organizations))
			for index := range organizations {
				views = append(views, organizationView(&organizations[index], now))
			}

			return nil
		})

	return views, err
}

// AdminApproveOrganization は申請を承認し、Google のアカウントの扱いを決める。貸出は作らない。
func (s *OrganizationAdminService) AdminApproveOrganization(
	ctx context.Context,
	caller appactor.Principal,
	id string,
	google GoogleAccountsInput,
	workspaceCanCreate bool,
) (OrganizationView, error) {
	return s.updateOrganizationAsLender(ctx, caller, "organization.approve", id,
		func(tx ManagementTransaction, organization *domain.Organization, _ time.Time) error {
			accounts, err := googleAccounts(google)
			if err != nil {
				return err
			}

			err = checkWorkspaceDomain(ctx, tx, organization.ID(), accounts)
			if err != nil {
				return err
			}

			return organization.Approve(accounts, workspaceCanCreate)
		})
}

// AdminUpdateOrganization は招待制の組織の Google のアカウントの扱いを変える（D-78）。
func (s *OrganizationAdminService) AdminUpdateOrganization(
	ctx context.Context,
	caller appactor.Principal,
	id string,
	input UpdateOrganizationInput,
) (OrganizationView, error) {
	return s.updateOrganizationAsLender(ctx, caller, "organization.update", id,
		func(tx ManagementTransaction, organization *domain.Organization, _ time.Time) error {
			var accounts *domain.GoogleAccounts

			if input.GoogleAccounts != nil {
				value, err := googleAccounts(*input.GoogleAccounts)
				if err != nil {
					return err
				}

				err = checkWorkspaceDomain(ctx, tx, organization.ID(), value)
				if err != nil {
					return err
				}

				accounts = &value
			}

			return organization.UpdateSettings(accounts, input.WorkspaceMembersCanCreate)
		})
}

// AdminRejectOrganization は申請を却下する。組織は残さず、監査の記録に残す（D-79）。
func (s *OrganizationAdminService) AdminRejectOrganization(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) error {
	return s.organizationTransact(ctx, caller, "organization.reject", id,
		func(tx ManagementTransaction, actor organizationActor, _ time.Time) error {
			err := requireOrganizationLender(actor)
			if err != nil {
				return err
			}

			organization, err := tx.FindOrganization(ctx, domain.OrganizationID(id))
			if err != nil {
				return err
			}

			err = organization.CheckRejection()
			if err != nil {
				return err
			}

			return tx.DeleteOrganization(ctx, organization.ID())
		})
}

// AdminListGitHubInstallations は GitHub App のインストール先と、連携している組織を返す（D-80）。
func (s *OrganizationAdminService) AdminListGitHubInstallations(
	ctx context.Context,
	caller appactor.Principal,
) ([]GitHubInstallationView, error) {
	const action = "github_installation.list"

	installations, err := s.lenderInstallations(ctx, caller, action, "github-installations")
	if err != nil {
		return nil, err
	}

	views := make([]GitHubInstallationView, 0, len(installations))
	err = s.organizationTransact(ctx, caller, action, "github-installations",
		func(tx ManagementTransaction, _ organizationActor, _ time.Time) error {
			organizations, listErr := tx.ListOrganizations(ctx)
			if listErr != nil {
				return listErr
			}

			views = make([]GitHubInstallationView, 0, len(installations))
			for _, installation := range installations {
				linked := ""

				for index := range organizations {
					if organizations[index].GitHubOrg().ID() == installation.ID {
						linked = string(organizations[index].ID())
					}
				}

				views = append(
					views,
					GitHubInstallationView{Org: installation, OrganizationID: linked},
				)
			}

			return nil
		})

	return views, err
}

// AdminCreateGitHubOrganization はインストール先の Org から組織を作る。貸出は付けない（D-80）。
func (s *OrganizationAdminService) AdminCreateGitHubOrganization(
	ctx context.Context,
	caller appactor.Principal,
	githubOrgID string,
) (OrganizationView, error) {
	const action = "organization.github.create"

	org, err := s.installedOrg(ctx, caller, action, githubOrgID)
	if err != nil {
		return OrganizationView{}, err
	}

	var view OrganizationView

	err = s.organizationTransact(ctx, caller, action, githubOrgID,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			createErr := requireOrganizationLender(actor)
			if createErr != nil {
				return createErr
			}

			createErr = checkGitHubOrgUnlinked(ctx, tx, "", org.ID())
			if createErr != nil {
				return createErr
			}

			organization, createErr := domain.NewGitHubOrganization(
				domain.OrganizationID(s.invitations.secrets.NewOrganizationID()),
				org,
				now,
			)
			if createErr != nil {
				return createErr
			}

			view = organizationView(&organization, now)

			return tx.AddOrganization(ctx, &organization)
		})

	return view, err
}

// AdminPreviewGitHubConversion は何も変えずに、GitHub の Org 連携に変えたときに失われるものを返す。
func (s *OrganizationAdminService) AdminPreviewGitHubConversion(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) (GitHubConversionView, error) {
	var view GitHubConversionView

	err := s.organizationTransact(ctx, caller, "organization.github.preview", id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			err := requireOrganizationLender(actor)
			if err != nil {
				return err
			}

			organization, err := tx.FindOrganization(ctx, domain.OrganizationID(id))
			if err != nil {
				return err
			}

			preview, err := organization.PreviewGitHubConversion()
			if err != nil {
				return err
			}

			removed, err := memberViews(ctx, tx, preview.RemovedMembers, now)
			if err != nil {
				return err
			}

			unused, err := tx.UnusedInvitationIDs(ctx, organization.ID(), now)
			if err != nil {
				return err
			}

			view = GitHubConversionView{
				RemovedMembers:        removed,
				OrganizationAdmins:    preview.AdminCount,
				UnusedInvitationCount: len(unused),
				Confirmation:          conversionConfirmation(&organization, unused),
			}

			return nil
		})

	return view, err
}

// conversionConfirmation binds the confirmation to a stored organization and its live invitations.
func conversionConfirmation(organization *domain.Organization, unused []string) string {
	fields := append(
		[]string{string(organization.ID()), strconv.Itoa(organization.Version())},
		unused...)
	digest := sha256.Sum256([]byte(strings.Join(fields, "\x00")))

	return hex.EncodeToString(digest[:])
}

// AdminConvertOrganizationToGitHub は招待制の組織を GitHub の Org 連携の組織に変える（D-80）。
func (s *OrganizationAdminService) AdminConvertOrganizationToGitHub(
	ctx context.Context,
	caller appactor.Principal,
	id, githubOrgID, confirmation string,
) (OrganizationView, error) {
	const action = "organization.github.convert"

	org, err := s.installedOrg(ctx, caller, action, githubOrgID)
	if err != nil {
		return OrganizationView{}, err
	}

	return s.updateOrganizationAsLender(ctx, caller, action, id,
		func(tx ManagementTransaction, organization *domain.Organization, now time.Time) error {
			err := checkGitHubOrgUnlinked(ctx, tx, organization.ID(), org.ID())
			if err != nil {
				return err
			}

			unused, err := tx.UnusedInvitationIDs(ctx, organization.ID(), now)
			if err != nil {
				return err
			}

			if conversionConfirmation(organization, unused) != confirmation {
				return apperror.New(
					apperror.KindConflict,
					"organization.conversion_preview_changed",
					"organization changed since the conversion preview",
				)
			}

			err = organization.ConvertToGitHub(org)
			if err != nil {
				return err
			}

			return tx.DeleteUnusedInvitations(ctx, organization.ID())
		})
}

func (s *OrganizationAdminService) updateOrganizationAsLender(
	ctx context.Context,
	caller appactor.Principal,
	action, id string,
	change func(tx ManagementTransaction, organization *domain.Organization, now time.Time) error,
) (OrganizationView, error) {
	var view OrganizationView

	err := s.organizationTransact(ctx, caller, action, id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			err := requireOrganizationLender(actor)
			if err != nil {
				return err
			}

			organization, err := tx.FindOrganization(ctx, domain.OrganizationID(id))
			if err != nil {
				return err
			}

			err = change(tx, &organization, now)
			if err != nil {
				return err
			}

			view = organizationView(&organization, now)

			return tx.SaveOrganization(ctx, &organization)
		})

	return view, err
}

// lenderInstallations は貸し手であることを確かめてから、トランザクションの外で GitHub を読む。
func (s *OrganizationAdminService) lenderInstallations(
	ctx context.Context,
	caller appactor.Principal,
	action, target string,
) ([]GitHubOrgRef, error) {
	err := s.authorizeOrganization(ctx, caller, action, target,
		func(_ ManagementTransaction, actor organizationActor, _ time.Time) error {
			return requireOrganizationLender(actor)
		})
	if err != nil {
		return nil, err
	}

	installations, err := s.githubInstallations.ListInstallations(ctx)
	if err != nil {
		s.recordManagement(ctx, caller, action, target, err)

		return nil, err
	}

	return installations, nil
}

func (s *OrganizationAdminService) installedOrg(
	ctx context.Context,
	caller appactor.Principal,
	action, githubOrgID string,
) (domain.GitHubOrg, error) {
	installations, err := s.lenderInstallations(ctx, caller, action, githubOrgID)
	if err != nil {
		return domain.GitHubOrg{}, err
	}

	index := slices.IndexFunc(installations, func(installation GitHubOrgRef) bool {
		return installation.ID == githubOrgID
	})
	if index < 0 {
		err = apperror.Invalid(
			"githubOrgId",
			"github_org.not_installed",
			"the GitHub App is not installed on this org",
		)
		s.recordManagement(ctx, caller, action, githubOrgID, err)

		return domain.GitHubOrg{}, err
	}

	org, err := domain.NewGitHubOrg(installations[index].ID, installations[index].Name)
	if err != nil {
		err = organizationError(err)
		s.recordManagement(ctx, caller, action, githubOrgID, err)

		return domain.GitHubOrg{}, err
	}

	return org, nil
}

// checkWorkspaceDomain は1つのドメインを「Workspace 全体」にできる組織を1つに限る（D-78）。
func checkWorkspaceDomain(
	ctx context.Context,
	tx ManagementTransaction,
	self domain.OrganizationID,
	google domain.GoogleAccounts,
) error {
	if google.WorkspaceDomain() == "" {
		return nil
	}

	organizations, err := tx.ListOrganizations(ctx)
	if err != nil {
		return err
	}

	for index := range organizations {
		organization := &organizations[index]
		if organization.ID() != self && organization.Approved() &&
			organization.GoogleAccounts().WorkspaceDomain() == google.WorkspaceDomain() {
			return apperror.New(
				apperror.KindConflict,
				"organization.workspace_domain_already_linked",
				"another organization uses this workspace domain",
			)
		}
	}

	return nil
}

// checkGitHubOrgUnlinked は1つの Org を連携できる組織を1つに限る（D-80）。
func checkGitHubOrgUnlinked(
	ctx context.Context,
	tx ManagementTransaction,
	self domain.OrganizationID,
	githubOrgID string,
) error {
	organizations, err := tx.ListOrganizations(ctx)
	if err != nil {
		return err
	}

	for index := range organizations {
		organization := &organizations[index]
		if organization.ID() != self && organization.GitHubOrg().ID() == githubOrgID {
			return apperror.New(
				apperror.KindConflict,
				"organization.github_org_already_linked",
				"another organization is linked to this org",
			)
		}
	}

	return nil
}
