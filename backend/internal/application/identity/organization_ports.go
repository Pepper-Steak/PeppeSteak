package identity

import (
	"context"
	"errors"
)

// GitHubIssuer は GitHub のアカウントを外部 ID にするときの発行元（D-77）。
const GitHubIssuer = "https://github.com"

// ErrGitHubUserNotFound は GitHub にそのアカウントがないことを示す。
var ErrGitHubUserNotFound = errors.New("identity: github user not found")

// ErrGitHubUnavailable は GitHub に問い合わせられなかったこと（通信の失敗、レート制限、想定外の応答）を示す。
var ErrGitHubUnavailable = errors.New("identity: github unavailable")

// GitHubAccount は GitHub の `GET /users/{username}` などから読んだアカウント。
type GitHubAccount struct {
	// ID は数値の ID を文字列で表す。外部 ID の主体に使う。
	ID        string
	Login     string
	Name      string
	AvatarURL string
}

// GitHubUsers は GitHub のアカウントを読む port（D-58）。DB のトランザクションの外で呼ぶ。
// 問い合わせに失敗したときは ErrGitHubUnavailable を包んで返す。
type GitHubUsers interface {
	// FindByLogin は見つからなければ ErrGitHubUserNotFound を返す。
	FindByLogin(ctx context.Context, login string) (GitHubAccount, error)
	// FindByID は見つからなければ ErrGitHubUserNotFound を返す。
	FindByID(ctx context.Context, id string) (GitHubAccount, error)
}

// GitHubOrgRef は GitHub App のインストール先の Org。
type GitHubOrgRef struct {
	ID   string
	Name string
}

// GitHubInstallations は GitHub App のインストール先を読む port（D-80）。DB のトランザクションの外で呼ぶ。
type GitHubInstallations interface {
	ListInstallations(ctx context.Context) ([]GitHubOrgRef, error)
}
