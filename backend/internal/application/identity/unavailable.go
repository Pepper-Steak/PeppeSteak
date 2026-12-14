package identity

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// GitHubNotConnected は GitHub App をつなぐまで組み立てで渡す。どの照会も 501 を返す。
type GitHubNotConnected struct{}

// FindByLogin は 501 を返す。
func (GitHubNotConnected) FindByLogin(context.Context, string) (GitHubAccount, error) {
	return GitHubAccount{}, githubNotConnected()
}

// FindByID は 501 を返す。
func (GitHubNotConnected) FindByID(context.Context, string) (GitHubAccount, error) {
	return GitHubAccount{}, githubNotConnected()
}

// ListInstallations は 501 を返す。
func (GitHubNotConnected) ListInstallations(context.Context) ([]GitHubOrgRef, error) {
	return nil, githubNotConnected()
}

// SessionsNotConnected は IdP のセッションをつなぐまで組み立てで渡す。招待の受け入れとログアウトは 501 を返す。
type SessionsNotConnected struct{}

// AcceptInvitation は 501 を返す。
func (SessionsNotConnected) AcceptInvitation(context.Context, string) error {
	return apperror.NotImplemented("IdP sessions are not connected")
}

// Logout は 501 を返す。
func (SessionsNotConnected) Logout(context.Context) error {
	return apperror.NotImplemented("IdP sessions are not connected")
}

// NoOrganizations は組織を扱わない組み立て（テストなど）で渡す。どの利用者もどの組織にも属さない。
type NoOrganizations struct{}

// ListOrganizationsForUser は所属がないことを返す。
func (NoOrganizations) ListOrganizationsForUser(
	context.Context,
	domain.UserID,
) ([]domain.UserMembership, error) {
	return nil, nil
}

// FindOrganization は domain.ErrOrganizationNotFound を返す。
func (NoOrganizations) FindOrganization(
	context.Context,
	domain.OrganizationID,
) (domain.Organization, error) {
	return domain.Organization{}, domain.ErrOrganizationNotFound
}
