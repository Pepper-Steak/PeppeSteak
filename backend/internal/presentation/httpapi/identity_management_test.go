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
	presactions "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/actionrequired"
	prescompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	presentation "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	presprocessmanager "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
)

type managementAuth struct{ store *identitytest.Store }

func (a managementAuth) Authenticate(
	_ context.Context,
	token string,
) (app.AuthenticatedSession, error) {
	if token == "invalid" || a.store.Revoked[token] {
		return app.AuthenticatedSession{}, apperror.Unauthenticated()
	}

	id := token
	if strings.HasPrefix(token, "visitor") {
		id = ""
	}

	return app.AuthenticatedSession{
		Reference:   token,
		UserID:      id,
		Issuer:      "https://issuer.example",
		Subject:     token,
		DisplayName: "Name",
	}, nil
}

func managementHTTP(t *testing.T) (http.Handler, *identitytest.Store) {
	t.Helper()

	store := identitytest.NewStore()
	deps := &identitytest.Dependencies{}
	service := app.NewManagementService(store, deps, deps, nil)

	handler, err := httpapi.NewHandler(
		httpapi.Config{
			Server: httpapi.NewServer(httpapi.Handlers{
				Identity: presentation.NewHandler(nil, presentation.ManagementServices{
					Users: service,
				}, service),
				Lending:                  nil,
				Compute:                  nil,
				Instances:                prescompute.Handler{},
				Hosts:                    nil,
				TemplateAdmin:            nil,
				VMQueries:                prescompute.QueryHandler{},
				AdminInstances:           prescompute.AdminHandler{},
				Publication:              nil,
				PublicationRegistrations: nil,
				OperationQueries:         presprocessmanager.Handler{},
				ActionRequired:           presactions.Handler{},
			}),
			Authenticator:  managementAuth{store: store},
			AuditLogger:    nil,
			TrustedProxies: nil,
			AllowedOrigin:  "https://console.example",
			Logger:         slog.New(slog.DiscardHandler),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	return handler, store
}

func managementRequest(
	t *testing.T,
	handler http.Handler,
	method, path, body, session string,
) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(
		t.Context(),
		method,
		"/api/v1"+path,
		strings.NewReader(body),
	)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "https://console.example")
	request.Header.Set("Sec-Fetch-Site", "same-origin")

	if session != "" {
		request.Header.Set("Cookie", "__Host-session="+session)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	return response
}

func managementStatus(t *testing.T, response *httptest.ResponseRecorder, status int) {
	t.Helper()

	if response.Code != status {
		t.Fatalf("status=%d want=%d body=%s", response.Code, status, response.Body)
	}
}

func TestManagementHTTPAuthorization(t *testing.T) {
	t.Parallel()

	const token = "org-invitation-token-with-32-characters"

	for _, test := range []struct {
		name               string
		method, path, body string
		admin              bool
	}{
		{"list users", "GET", "/admin/users", "", true},
		{"create user", "POST", "/admin/users", `{"displayName":"User"}`, true},
		{"create invitation", "POST", "/admin/users/invited/invitations", "", true},
		{"delete external identity", "DELETE", "/admin/users/invited/external-identities/missing", "", true},
		{"logout", "POST", "/auth/logout", "", false},
		{"accept invitation", "POST", "/invitations/accept", `{"token":"` + token + `"}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			handler, store := managementHTTP(t)

			seedErr := identitytest.SeedOrganizationInvitation(
				store,
				token,
				identitytest.OrganizationState{
					Approved: true, InvitationBased: true, Administrators: 1,
				},
			)
			if seedErr != nil {
				t.Fatal(seedErr)
			}

			response := managementRequest(t, handler, test.method, test.path, test.body, "")
			managementStatus(t, response, 401)

			if test.admin {
				response = managementRequest(
					t,
					handler,
					test.method,
					test.path,
					test.body,
					"invited",
				)
				managementStatus(t, response, 403)

				if !strings.Contains(response.Body.String(), `"code":"auth.owner_required"`) {
					t.Fatalf("wrong code: %s", response.Body)
				}
			}
		})
	}
}

func TestManagementHTTPLifecycle(t *testing.T) {
	t.Parallel()

	handler, _ := managementHTTP(t)
	created := managementRequest(
		t,
		handler,
		"POST",
		"/admin/users",
		`{"displayName":"Borrower"}`,
		"owner",
	)
	managementStatus(t, created, 201)

	var result openapi.UserInvitation

	err := json.Unmarshal(created.Body.Bytes(), &result)
	if err != nil {
		t.Fatal(err)
	}

	accepted := managementRequest(
		t,
		handler,
		"POST",
		"/invitations/accept",
		`{"token":"`+result.Invitation.Token+`"}`,
		"visitor",
	)
	managementStatus(t, accepted, 204)
	managementStatus(
		t,
		managementRequest(
			t,
			handler,
			"POST",
			"/invitations/accept",
			`{"token":"`+result.Invitation.Token+`"}`,
			"visitor",
		),
		410,
	)
	extra := managementRequest(
		t,
		handler,
		"POST",
		"/admin/users/"+result.User.Id+"/invitations",
		"",
		"owner",
	)
	managementStatus(t, extra, 201)

	var invitation openapi.InvitationLink

	err = json.Unmarshal(extra.Body.Bytes(), &invitation)
	if err != nil {
		t.Fatal(err)
	}

	managementStatus(
		t,
		managementRequest(
			t,
			handler,
			"POST",
			"/invitations/accept",
			`{"token":"`+invitation.Token+`"}`,
			"visitor",
		),
		409,
	)
	listed := managementRequest(t, handler, "GET", "/admin/users", "", "owner")
	managementStatus(t, listed, 200)

	var users openapi.UserList

	err = json.Unmarshal(listed.Body.Bytes(), &users)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(listed.Body.String(), `"subject"`) {
		t.Fatal("subject exposed")
	}

	for _, user := range users.Items {
		if user.Id != result.User.Id {
			continue
		}

		if len(user.ExternalIdentities) != 1 {
			t.Fatal("link missing")
		}

		path := "/admin/users/" + user.Id + "/external-identities/" + user.ExternalIdentities[0].Id
		managementStatus(t, managementRequest(t, handler, "DELETE", path, "", "owner"), 204)
		managementStatus(t, managementRequest(t, handler, "DELETE", path, "", "owner"), 404)
	}

	logout := managementRequest(t, handler, "POST", "/auth/logout", "", "owner")
	managementStatus(t, logout, 204)

	if !strings.Contains(logout.Header().Get("Set-Cookie"), "Max-Age=0") ||
		logout.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("logout headers")
	}

	managementStatus(t, managementRequest(t, handler, "GET", "/admin/users", "", "owner"), 401)
}

func TestOrganizationInvitationHTTP(t *testing.T) {
	t.Parallel()

	const token = "organization-invitation-token-with-32-characters"

	for _, test := range []struct {
		name            string
		approved, based bool
		admins, status  int
	}{
		{"approved", true, true, 1, 204},
		{"pending", false, true, 1, 409},
		{"github", true, false, 1, 409},
		{"no_admin", true, true, 0, 409},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			handler, store := managementHTTP(t)

			err := identitytest.SeedOrganizationInvitation(
				store,
				token,
				identitytest.OrganizationState{
					Approved:        test.approved,
					InvitationBased: test.based,
					Administrators:  test.admins,
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			response := managementRequest(
				t,
				handler,
				"POST",
				"/invitations/accept",
				`{"token":"`+token+`"}`,
				"visitor",
			)
			managementStatus(t, response, test.status)

			if store.IsMember("lab", "invited") != (test.status == 204) {
				t.Fatal("membership does not match acceptance")
			}

			if test.status != 204 && len(store.Users["invited"].ExternalIdentities()) != 0 {
				t.Fatal("failed organization acceptance persisted a link")
			}
		})
	}
}

func TestManagementHTTPInvalidRequests(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name               string
		method, path, body string
		status             int
		code               string
	}{
		{"empty display name", "POST", "/admin/users", `{"displayName":""}`, 422, ""},
		{"blank display name", "POST", "/admin/users", `{"displayName":" "}`, 422, ""},
		{"malformed user body", "POST", "/admin/users", "{", 400, ""},
		{"invitation for unknown user", "POST", "/admin/users/missing/invitations", "", 404, ""},
		{"external identity for unknown user", "DELETE", "/admin/users/missing/external-identities/missing", "", 404, ""},
		{
			"unknown invitation",
			"POST",
			"/invitations/accept",
			`{"token":"unknown-invitation-token-at-least-32-characters"}`,
			404,
			"invitation.not_found",
		},
		{"missing token", "POST", "/invitations/accept", `{}`, 422, "request.required_field"},
		{"null token", "POST", "/invitations/accept", `{"token":null}`, 422, "request.required_field"},
		{"non-string token", "POST", "/invitations/accept", `{"token":123}`, 400, ""},
		{"empty token", "POST", "/invitations/accept", `{"token":""}`, 422, "invitation.invalid_token"},
		{
			"short ascii token",
			"POST",
			"/invitations/accept",
			`{"token":"1234567890123456789012345678901"}`,
			422,
			"invitation.invalid_token",
		},
		{
			"short multibyte token",
			"POST",
			"/invitations/accept",
			`{"token":"あいうえおかきくけこさしすせそたちつてとなにぬねのはひふへほま"}`,
			422,
			"invitation.invalid_token",
		},
		{
			"unknown multibyte token",
			"POST",
			"/invitations/accept",
			`{"token":"あいうえおかきくけこさしすせそたちつてとなにぬねのはひふへほまみ"}`,
			404,
			"invitation.not_found",
		},
		{
			"unknown full-length ascii token",
			"POST",
			"/invitations/accept",
			`{"token":"12345678901234567890123456789012"}`,
			404,
			"invitation.not_found",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			handler, _ := managementHTTP(t)
			response := managementRequest(t, handler, test.method, test.path, test.body, "owner")
			managementStatus(t, response, test.status)

			if test.code != "" &&
				!strings.Contains(response.Body.String(), `"code":"`+test.code+`"`) {
				t.Fatalf("wrong code for %s %s: %s", test.method, test.path, response.Body)
			}
		})
	}

	for _, testCase := range []struct{ name, body string }{
		{"missing token field", `{}`},
		{"empty token value", `{"token":""}`},
	} {
		t.Run(testCase.name+" field details", func(t *testing.T) {
			t.Parallel()

			handler, _ := managementHTTP(t)
			response := managementRequest(
				t,
				handler,
				http.MethodPost,
				"/invitations/accept",
				testCase.body,
				"owner",
			)

			var problem openapi.Problem

			err := json.Unmarshal(response.Body.Bytes(), &problem)
			if err != nil {
				t.Fatal(err)
			}

			if problem.Errors == nil || len(*problem.Errors) != 1 ||
				(*problem.Errors)[0].Field != "token" {
				t.Fatalf("problem fields = %+v, want token", problem.Errors)
			}
		})
	}
}

// 利用者に結び付いていないセッションは、招待の受け入れとログアウトのほかは 401 になる。
func TestSessionWithoutUserReachesOnlyInvitationAndLogout(t *testing.T) {
	t.Parallel()

	handler, _ := managementHTTP(t)

	for _, request := range []struct{ method, path, body string }{
		{"GET", "/me", ""},
		{"GET", "/admin/users", ""},
		{"GET", "/organizations", ""},
		// 契約にない経路とメソッドも 401 にし、404・405 で経路の有無を漏らさない。
		{"GET", "/does-not-exist", ""},
		{"GET", "/auth/logout", ""},
	} {
		managementStatus(
			t,
			managementRequest(t, handler, request.method, request.path, request.body, "visitor"),
			401,
		)
	}

	managementStatus(t, managementRequest(t, handler, "POST", "/auth/logout", "", "visitor"), 204)
}
