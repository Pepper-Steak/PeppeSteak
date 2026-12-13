package identity

import "context"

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
