package httpapi_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity/identitytest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	presentation "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/identity"
	lendinghandler "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

type managementAuthenticator struct{}

func (managementAuthenticator) Authenticate(context.Context, string) (app.Principal, error) {
	return app.Principal{}, apperror.Unauthenticated()
}

func (managementAuthenticator) VerifySession(
	_ context.Context,
	token string,
) (app.AuthenticatedSession, error) {
	if token == "invalid" {
		return app.AuthenticatedSession{}, apperror.Unauthenticated()
	}

	id := token
	if token == "visitor" {
		id = ""
	}

	return app.AuthenticatedSession{
		Reference:   token,
		UserID:      id,
		Issuer:      "https://issuer.example",
		Subject:     token,
		DisplayName: token,
	}, nil
}

func managementRequest(
	t *testing.T,
	handler http.Handler,
	method, path, body, session string,
) *httptest.ResponseRecorder {
	t.Helper()

	r := httptest.NewRequestWithContext(
		t.Context(),
		method,
		"/api/v1"+path,
		strings.NewReader(body),
	)
	r.Header.Set("Origin", "https://console.example")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("Content-Type", "application/json")

	if session != "" {
		r.Header.Set("Cookie", "__Host-session="+session)
	}

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)

	return w
}

func TestIdentityManagementHTTP(t *testing.T) {
	t.Parallel()

	store := identitytest.NewStore()
	deps := &identitytest.Dependencies{}
	service := app.NewManagementService(store, deps, deps, nil)
	// The fixture exposes creation through a dedicated helper, without a real database.
	identitytest.SeedOwner(store)

	handler := httpapi.NewHandler(
		httpapi.Config{
			Server: httpapi.NewServer(
				presentation.NewHandlerWithManagement(nil, service),
				lendinghandler.NewHandler(nil),
			),
			Authenticator:  managementAuthenticator{},
			AuditLogger:    nil,
			TrustedProxies: nil,
			AllowedOrigin:  "https://console.example",
			Logger:         slog.New(slog.DiscardHandler),
		},
	)

	created := managementRequest(
		t,
		handler,
		"POST",
		"/admin/users",
		`{"displayName":"Borrower"}`,
		"owner",
	)
	if created.Code != 201 {
		t.Fatalf("create: %d %s", created.Code, created.Body)
	}

	var result openapi.UserInvitation

	err := json.Unmarshal(created.Body.Bytes(), &result)
	if err != nil {
		t.Fatal(err)
	}

	acceptBody := `{"token":"` + result.Invitation.Token + `"}`

	checks := []struct {
		method, path, body, session string
		status                      int
	}{
		{"GET", "/admin/users", "", "owner", 200},
		{"POST", "/admin/users", `{"displayName":""}`, "owner", 422},
		{"POST", "/admin/users", "{", "owner", 400},
		{"POST", "/admin/users/absent/invitations", "", "owner", 404},
		{"POST", "/admin/users/" + result.User.Id + "/invitations", "", "owner", 201},
		{
			"POST",
			"/invitations/accept",
			`{"token":"unknown-token-with-at-least-32-characters"}`,
			"visitor",
			404,
		},
		{"POST", "/invitations/accept", acceptBody, "visitor", 204},
		{"POST", "/invitations/accept", acceptBody, "visitor", 410},
		{
			"DELETE",
			"/admin/users/" + result.User.Id + "/external-identities/absent",
			"",
			"owner",
			404,
		},
		{"POST", "/auth/logout", "", "visitor", 204},
	}
	for _, check := range checks {
		response := managementRequest(
			t,
			handler,
			check.method,
			check.path,
			check.body,
			check.session,
		)
		if response.Code != check.status {
			t.Errorf(
				"%s %s: %d want %d: %s",
				check.method,
				check.path,
				response.Code,
				check.status,
				response.Body,
			)
		}

		if check.path == "/auth/logout" &&
			!strings.Contains(response.Header().Get("Set-Cookie"), "Max-Age=0") {
			t.Error("logout did not clear cookie")
		}
	}

	for _, check := range checks {
		response := managementRequest(t, handler, check.method, check.path, check.body, "")
		if response.Code != 401 {
			t.Errorf("unauthenticated %s: %d", check.path, response.Code)
		}

		if !strings.HasPrefix(check.path, "/admin/") {
			continue
		}

		response = managementRequest(
			t,
			handler,
			check.method,
			check.path,
			`{"displayName":"Name"}`,
			result.User.Id,
		)
		if response.Code != 403 {
			t.Errorf("borrower %s: %d", check.path, response.Code)
		}
	}

	verifyUnlinkHTTP(t, handler, result.User.Id)
}

func verifyUnlinkHTTP(t *testing.T, handler http.Handler, userID string) {
	t.Helper()

	response := managementRequest(t, handler, "GET", "/admin/users", "", "owner")

	var users openapi.UserList

	err := json.Unmarshal(response.Body.Bytes(), &users)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(response.Body.String(), `"subject"`) {
		t.Fatal("subject exposed")
	}

	for _, user := range users.Items {
		if user.Id != userID {
			continue
		}

		if len(user.ExternalIdentities) != 1 {
			t.Fatal("missing external identity")
		}

		path := "/admin/users/" + userID + "/external-identities/" + user.ExternalIdentities[0].Id

		response = managementRequest(t, handler, "DELETE", path, "", "owner")
		if response.Code != 204 {
			t.Fatalf("unlink: %d %s", response.Code, response.Body)
		}

		response = managementRequest(t, handler, "DELETE", path, "", "owner")
		if response.Code != 404 {
			t.Fatalf("repeated unlink: %d", response.Code)
		}

		return
	}

	t.Fatal("user missing from list")
}
