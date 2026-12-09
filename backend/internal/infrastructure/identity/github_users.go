package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
)

const (
	githubAPIVersion       = "2022-11-28"
	githubRequestTimeout   = 10 * time.Second
	githubMaxResponseBytes = 1 << 20
	githubMaxLoginBytes    = 39
)

var errGitHubStatus = errors.New("identity: unexpected github status")

// GitHubUsers reads public GitHub accounts through the REST API (D-58).
// It sends no credentials; the account is identified by its numeric ID afterwards.
type GitHubUsers struct {
	client  *http.Client
	baseURL string
}

// NewGitHubUsers creates the adapter. baseURL is https://api.github.com in production.
func NewGitHubUsers(client *http.Client, baseURL string) *GitHubUsers {
	return &GitHubUsers{client: client, baseURL: baseURL}
}

type githubUserResponse struct {
	ID        int64   `json:"id"`
	Login     string  `json:"login"`
	Name      *string `json:"name"`
	AvatarURL string  `json:"avatar_url"` //nolint:tagliatelle // GitHub REST API のフィールド名
}

// FindByLogin implements GET /users/{username}.
func (g *GitHubUsers) FindByLogin(
	ctx context.Context,
	login string,
) (appidentity.GitHubAccount, error) {
	if !validGitHubLogin(login) {
		return appidentity.GitHubAccount{}, appidentity.ErrGitHubUserNotFound
	}

	return g.get(ctx, "users", login)
}

// FindByID implements GET /user/{account_id}.
func (g *GitHubUsers) FindByID(
	ctx context.Context,
	id string,
) (appidentity.GitHubAccount, error) {
	_, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return appidentity.GitHubAccount{}, appidentity.ErrGitHubUserNotFound
	}

	return g.get(ctx, "user", id)
}

func (g *GitHubUsers) get(
	ctx context.Context,
	collection, key string,
) (appidentity.GitHubAccount, error) {
	ctx, cancel := context.WithTimeout(ctx, githubRequestTimeout)
	defer cancel()

	target, err := url.JoinPath(g.baseURL, collection, key)
	if err != nil {
		return appidentity.GitHubAccount{}, fmt.Errorf("build github url: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return appidentity.GitHubAccount{}, fmt.Errorf("build github request: %w", err)
	}

	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-Github-Api-Version", githubAPIVersion)
	request.Header.Set("User-Agent", "PeppeSteak")

	response, err := g.client.Do(request)
	if err != nil {
		return appidentity.GitHubAccount{}, fmt.Errorf("call github: %w", err)
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode == http.StatusNotFound {
		return appidentity.GitHubAccount{}, appidentity.ErrGitHubUserNotFound
	}

	if response.StatusCode != http.StatusOK {
		return appidentity.GitHubAccount{}, fmt.Errorf(
			"%w: %d",
			errGitHubStatus,
			response.StatusCode,
		)
	}

	var body githubUserResponse

	err = json.NewDecoder(io.LimitReader(response.Body, githubMaxResponseBytes)).Decode(&body)
	if err != nil {
		return appidentity.GitHubAccount{}, fmt.Errorf("decode github user: %w", err)
	}

	if body.ID <= 0 || body.Login == "" {
		return appidentity.GitHubAccount{}, fmt.Errorf("%w: missing id", errGitHubStatus)
	}

	name := ""
	if body.Name != nil {
		name = *body.Name
	}

	return appidentity.GitHubAccount{
		ID:        strconv.FormatInt(body.ID, 10),
		Login:     body.Login,
		Name:      name,
		AvatarURL: body.AvatarURL,
	}, nil
}

// validGitHubLogin follows GitHub's rule: alphanumerics and single hyphens, at most 39 bytes.
func validGitHubLogin(login string) bool {
	if login == "" || len(login) > githubMaxLoginBytes {
		return false
	}

	for _, character := range login {
		if (character < 'a' || character > 'z') && (character < 'A' || character > 'Z') &&
			(character < '0' || character > '9') && character != '-' {
			return false
		}
	}

	return true
}
