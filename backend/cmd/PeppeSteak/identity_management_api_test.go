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
	client := newAPIClient(t)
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
