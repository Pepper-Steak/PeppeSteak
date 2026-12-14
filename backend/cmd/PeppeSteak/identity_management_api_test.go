package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

func TestIdentityManagementUsesDatabase(t *testing.T) {
	t.Parallel()
	client := newTestAPI(t)
	owner := client.login("dev-owner")
	borrower := client.login("dev-alice")
	headers := map[string]string{
		"Cookie":         "__Host-session=" + owner,
		"Origin":         testOrigin,
		"Sec-Fetch-Site": "same-origin",
		"Content-Type":   "application/json",
	}

	created := client.raw(
		http.MethodPost,
		"/api/v1/admin/users",
		[]byte(`{"displayName":"Alice Example"}`),
		headers,
	)
	if created.status != http.StatusCreated {
		t.Fatalf("create = %d %s", created.status, created.body)
	}

	var body openapi.UserInvitation

	err := json.Unmarshal(created.body, &body)
	if err != nil {
		t.Fatal(err)
	}

	if body.User.Id == "" || len(body.Invitation.Token) < 32 {
		t.Fatalf("invalid response %s", created.body)
	}

	var digest string

	err = client.db.QueryRowContext(
		context.Background(),
		"SELECT digest FROM identity_invitations WHERE user_id = ?",
		body.User.Id,
	).
		Scan(&digest)
	if err != nil {
		t.Fatal(err)
	}

	if digest == body.Invitation.Token || digest == "" {
		t.Fatal("invitation token was not hashed")
	}

	headers["Cookie"] = "__Host-session=" + borrower

	denied := client.raw(http.MethodGet, "/api/v1/admin/users", nil, headers)
	if denied.status != http.StatusForbidden {
		t.Fatalf("borrower list = %d %s", denied.status, denied.body)
	}
}

func TestUnconnectedIdentitySessionOperations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, method, path, body string
	}{
		{"unlink", http.MethodDelete, "/api/v1/admin/users/dev-alice/external-identities/link", ""},
		{
			"accept",
			http.MethodPost,
			"/api/v1/invitations/accept",
			`{"token":"abcdefghijklmnopqrstuvwxyz0123456789"}`,
		},
		{"logout", http.MethodPost, "/api/v1/auth/logout", ""},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			client := newTestAPI(t)
			owner := client.login("dev-owner")

			_, err := client.db.ExecContext(
				t.Context(),
				`INSERT INTO identity_external_identities
				(id, issuer, subject, display_name, linked_at, user_id) VALUES (?, ?, ?, ?, ?, ?)`,
				"link", "issuer", "subject", "Alice", "2026-01-01T00:00:00Z", "dev-alice",
			)
			if err != nil {
				t.Fatal(err)
			}

			headers := map[string]string{
				"Cookie":         "__Host-session=" + owner,
				"Origin":         testOrigin,
				"Sec-Fetch-Site": "same-origin",
				"Content-Type":   "application/json",
			}

			res := client.raw(testCase.method, testCase.path, []byte(testCase.body), headers)
			if res.status != http.StatusNotImplemented {
				t.Errorf("status = %d, body = %s", res.status, res.body)

				return
			}

			requireProblem(t, res, http.StatusNotImplemented, "identity.not_connected")

			var count int

			err = client.db.QueryRowContext(
				t.Context(),
				"SELECT COUNT(*) FROM identity_external_identities WHERE id = ?",
				"link",
			).Scan(&count)
			if err != nil || count != 1 {
				t.Fatalf("external identity count = %d, error = %v", count, err)
			}
		})
	}
}

// セッションの保存先が未接続でも、貸し手でない利用者には 501 ではなく 403 を返す（認可が先）。
func TestUnlinkExternalIdentityAuthorizesBeforeUnconnectedSessions(t *testing.T) {
	t.Parallel()

	client := newTestAPI(t)
	borrower := client.login("dev-alice")
	headers := map[string]string{
		"Cookie":         "__Host-session=" + borrower,
		"Origin":         testOrigin,
		"Sec-Fetch-Site": "same-origin",
	}

	res := client.raw(
		http.MethodDelete,
		"/api/v1/admin/users/dev-alice/external-identities/link",
		nil,
		headers,
	)
	requireProblem(t, res, http.StatusForbidden, "auth.owner_required")
}
