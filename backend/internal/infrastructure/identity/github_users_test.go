package identity_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	infra "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity"
)

func githubServer(t *testing.T) *infra.GitHubUsers {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Github-Api-Version") == "" || r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusBadRequest)

			return
		}

		switch r.URL.Path {
		case "/users/octocat", "/user/583231":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(
				`{"id":583231,"login":"octocat","name":"The Octocat",` +
					`"avatar_url":"https://avatars.githubusercontent.com/u/583231"}`,
			))
		case "/users/noname":
			_, _ = w.Write(
				[]byte(`{"id":7,"login":"noname","name":null,"avatar_url":"https://a/7"}`),
			)
		case "/users/broken":
			w.WriteHeader(http.StatusInternalServerError)
		case "/users/limited":
			w.WriteHeader(http.StatusTooManyRequests)
		case "/users/malformed":
			_, _ = w.Write([]byte(`{"login":"malformed"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	return infra.NewGitHubUsers(server.Client(), server.URL)
}

func TestGitHubUsers(t *testing.T) {
	t.Parallel()

	users := githubServer(t)

	account, err := users.FindByLogin(t.Context(), "octocat")
	if err != nil {
		t.Fatal(err)
	}

	if account.ID != "583231" || account.Login != "octocat" || account.Name != "The Octocat" {
		t.Fatalf("account = %+v", account)
	}

	byID, err := users.FindByID(t.Context(), "583231")
	if err != nil || byID != account {
		t.Fatalf("by id = %+v, %v", byID, err)
	}

	noName, err := users.FindByLogin(t.Context(), "noname")
	if err != nil || noName.Name != "" {
		t.Fatalf("no name = %+v, %v", noName, err)
	}

	for _, testCase := range []struct {
		name  string
		login string
	}{
		{name: "missing user", login: "missing"},
		{name: "path traversal", login: "../user/1"},
		{name: "space", login: "a b"},
		{name: "empty", login: ""},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, lookupErr := users.FindByLogin(t.Context(), testCase.login)
			if !errors.Is(lookupErr, appidentity.ErrGitHubUserNotFound) {
				t.Fatalf("%q: %v", testCase.login, lookupErr)
			}
		})
	}

	_, err = users.FindByID(t.Context(), "abc")
	if !errors.Is(err, appidentity.ErrGitHubUserNotFound) {
		t.Fatalf("non-numeric id: %v", err)
	}

	for _, login := range []string{"broken", "limited", "malformed"} {
		_, err = users.FindByLogin(t.Context(), login)
		if !errors.Is(err, appidentity.ErrGitHubUnavailable) {
			t.Fatalf("%s: %v", login, err)
		}
	}
}

func TestGitHubUsersUnreachable(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.NotFoundHandler())
	users := infra.NewGitHubUsers(server.Client(), server.URL)
	server.Close()

	_, err := users.FindByID(t.Context(), "583231")
	if !errors.Is(err, appidentity.ErrGitHubUnavailable) {
		t.Fatalf("unreachable: %v", err)
	}
}
