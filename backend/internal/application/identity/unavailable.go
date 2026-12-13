package identity

import (
	"context"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// GitHubNotConnected は GitHub App をつなぐまで組み立てで渡す。どの照会も github.not_connected を返す。
type GitHubNotConnected struct{}

// FindByLogin は github.not_connected を返す。
func (GitHubNotConnected) FindByLogin(context.Context, string) (GitHubAccount, error) {
	return GitHubAccount{}, githubNotConnected()
}

// FindByID は github.not_connected を返す。
func (GitHubNotConnected) FindByID(context.Context, string) (GitHubAccount, error) {
	return GitHubAccount{}, githubNotConnected()
}

// ListInstallations は github.not_connected を返す。
func (GitHubNotConnected) ListInstallations(context.Context) ([]GitHubOrgRef, error) {
	return nil, githubNotConnected()
}

// NoOrganizations は組織を扱わない組み立て（テストなど）で渡す。どの利用者もどの組織にも属さない。
type NoOrganizations struct{}

// ListOrganizationsForUser は所属がないことを返す。
func (NoOrganizations) ListOrganizationsForUser(
	context.Context,
	domain.UserID,
) ([]domain.Organization, error) {
	return nil, nil
}

// FindOrganization は domain.ErrOrganizationNotFound を返す。
func (NoOrganizations) FindOrganization(
	context.Context,
	domain.OrganizationID,
) (domain.Organization, error) {
	return domain.Organization{}, domain.ErrOrganizationNotFound
}
