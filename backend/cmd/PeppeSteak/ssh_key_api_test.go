package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

type sshKeyFixture struct {
	api         *apiClient
	alice       string
	bob         string
	line        string
	fingerprint string
	created     sshKeyBody
}

func newSSHKeyFixture(t *testing.T) sshKeyFixture {
	t.Helper()

	api := newTestAPI(t)
	alice := api.login("dev-alice")
	bob := api.login("dev-bob")
	generated := ed25519Line(t)

	res := api.as(
		alice,
		http.MethodPost,
		"/ssh-keys",
		map[string]string{"name": "laptop", "publicKey": generated.line + " alice@laptop"},
	)
	if res.status != http.StatusCreated {
		t.Fatalf("register: status %d; body %s", res.status, res.body)
	}

	var created sshKeyBody

	res.json(t, &created)

	if created.Name != "laptop" || created.Fingerprint != generated.fingerprint ||
		created.ID == "" {
		t.Fatalf("created = %+v, want fingerprint %s", created, generated.fingerprint)
	}

	return sshKeyFixture{
		api: api, alice: alice, bob: bob, line: generated.line,
		fingerprint: generated.fingerprint, created: created,
	}
}

func TestSSHKeyLifecycle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		run  func(*testing.T, sshKeyFixture)
	}{
		{
			name: "owner sees it",
			run: func(t *testing.T, fixture sshKeyFixture) {
				t.Helper()

				var list struct {
					Items []sshKeyBody `json:"items"`
				}
				fixture.api.as(fixture.alice, http.MethodGet, "/ssh-keys", nil).json(t, &list)

				if len(list.Items) != 1 || list.Items[0] != fixture.created {
					t.Fatalf("items = %+v", list.Items)
				}
			},
		},
		{
			name: "another user does not see it",
			run: func(t *testing.T, fixture sshKeyFixture) {
				t.Helper()

				var list struct {
					Items []sshKeyBody `json:"items"`
				}
				fixture.api.as(fixture.bob, http.MethodGet, "/ssh-keys", nil).json(t, &list)

				if len(list.Items) != 0 {
					t.Fatalf("bob sees %+v", list.Items)
				}
			},
		},
		{
			name: "another user cannot delete it and learns nothing",
			run: func(t *testing.T, fixture sshKeyFixture) {
				t.Helper()

				missing := fixture.api.as(
					fixture.bob, http.MethodDelete, "/ssh-keys/"+fixture.created.ID, nil,
				)
				requireProblem(t, missing, http.StatusNotFound, "ssh_key.not_found")

				unknown := fixture.api.as(
					fixture.bob, http.MethodDelete, "/ssh-keys/does-not-exist", nil,
				)
				requireProblem(t, unknown, http.StatusNotFound, "ssh_key.not_found")

				if !bytes.Equal(missing.body, unknown.body) {
					t.Errorf(
						"another user's ID and an unknown ID must look identical:\n%s\n%s",
						missing.body,
						unknown.body,
					)
				}
			},
		},
		{
			name: "the same key cannot be registered again by anyone",
			run: func(t *testing.T, fixture sshKeyFixture) {
				t.Helper()

				body := map[string]string{"name": "again", "publicKey": fixture.line}
				for _, user := range []string{fixture.alice, fixture.bob} {
					requireProblem(
						t,
						fixture.api.as(user, http.MethodPost, "/ssh-keys", body),
						http.StatusConflict,
						"ssh_key.already_registered",
					)
				}
			},
		},
		{
			name: "owner deletes it",
			run: func(t *testing.T, fixture sshKeyFixture) {
				t.Helper()

				res := fixture.api.as(
					fixture.alice,
					http.MethodDelete,
					"/ssh-keys/"+fixture.created.ID,
					nil,
				)
				if res.status != http.StatusNoContent {
					t.Fatalf("delete: status = %d; body %s", res.status, res.body)
				}

				requireProblem(
					t,
					fixture.api.as(
						fixture.alice,
						http.MethodDelete,
						"/ssh-keys/"+fixture.created.ID,
						nil,
					),
					http.StatusNotFound,
					"ssh_key.not_found",
				)

				// Once deleted, the key can be registered by someone else.
				res = fixture.api.as(
					fixture.bob,
					http.MethodPost,
					"/ssh-keys",
					map[string]string{"name": "bobs", "publicKey": fixture.line},
				)
				if res.status != http.StatusCreated {
					t.Fatalf(
						"bob register after deletion: status = %d; body %s",
						res.status,
						res.body,
					)
				}
			},
		},
		{
			name: "successful key changes are audited",
			run: func(t *testing.T, fixture sshKeyFixture) {
				t.Helper()

				res := fixture.api.as(
					fixture.alice,
					http.MethodDelete,
					"/ssh-keys/"+fixture.created.ID,
					nil,
				)
				if res.status != http.StatusNoContent {
					t.Fatalf("delete: status = %d; body %s", res.status, res.body)
				}

				for _, action := range []string{"ssh_key.register", "ssh_key.delete"} {
					var reason string

					err := fixture.api.db.QueryRowContext(t.Context(), `
						SELECT reason FROM identity_audit_records
						WHERE action = ? AND actor_id = ? AND target = ? AND result = ?
					`, action, "dev-alice", "ssh_key/"+fixture.fingerprint, "success").Scan(&reason)
					if err != nil {
						t.Errorf("read audit record for %s: %v", action, err)

						continue
					}

					if reason != "normal" {
						t.Errorf("audit reason for %s = %q, want normal", action, reason)
					}
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			test.run(t, newSSHKeyFixture(t))
		})
	}
}

func TestRegisterSSHKeyRejectsBadKeys(t *testing.T) {
	t.Parallel()

	api := newTestAPI(t)
	session := api.login("dev-alice")

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	rsaPublic, err := ssh.NewPublicKey(&rsaKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}

	_, edPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	privateBlock, err := ssh.MarshalPrivateKey(edPrivate, "")
	if err != nil {
		t.Fatal(err)
	}

	edLine := ed25519Line(t).line

	tests := []struct {
		name      string
		keyName   string
		publicKey string
		code      string
		field     string
	}{
		{
			name:      "rsa",
			keyName:   "k",
			publicKey: string(ssh.MarshalAuthorizedKey(rsaPublic)),
			code:      "ssh_key.unsupported_type",
			field:     "publicKey",
		},
		{
			name:      "private key",
			keyName:   "k",
			publicKey: string(bytes.TrimSpace(pemBytes(privateBlock))),
			code:      "ssh_key.private_key",
			field:     "publicKey",
		},
		{
			name:      "garbage",
			keyName:   "k",
			publicKey: "not a key",
			code:      "ssh_key.malformed",
			field:     "publicKey",
		},
		{
			name:      "type spoofed",
			keyName:   "k",
			publicKey: "ssh-ed25519 " + strings.Fields(string(ssh.MarshalAuthorizedKey(rsaPublic)))[1],
			code:      "ssh_key.malformed",
			field:     "publicKey",
		},
		{
			name:      "authorized_keys option",
			keyName:   "k",
			publicKey: `command="id" ` + edLine,
			code:      "ssh_key.malformed",
			field:     "publicKey",
		},
		{
			name:      "empty name",
			keyName:   "",
			publicKey: edLine,
			code:      "ssh_key.invalid_name",
			field:     "name",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			res := api.as(
				session,
				http.MethodPost,
				"/ssh-keys",
				map[string]string{"name": test.keyName, "publicKey": test.publicKey},
			)
			prob := requireProblem(t, res, http.StatusUnprocessableEntity, test.code)

			if len(prob.Errors) != 1 || prob.Errors[0].Field != test.field {
				t.Errorf("errors = %+v, want one error on %q", prob.Errors, test.field)
			}
		})
	}

	t.Run("malformed JSON", func(t *testing.T) {
		t.Parallel()

		res := api.raw(
			http.MethodPost,
			"/api/v1/ssh-keys",
			[]byte(`{"name":1,"publicKey":"x"}`),
			map[string]string{
				"Cookie":         "__Host-session=" + session,
				"Origin":         testOrigin,
				"Sec-Fetch-Site": "same-origin",
				"Content-Type":   "application/json",
			},
		)

		problem := requireProblem(t, res, http.StatusBadRequest, "request.malformed")
		if strings.Contains(problem.Detail, "json:") ||
			strings.Contains(problem.Detail, "RegisterSSHKeyJSONRequestBody") {
			t.Fatalf("problem detail exposes decoder internals: %q", problem.Detail)
		}
	})

	t.Run("invalid JSON syntax", func(t *testing.T) {
		t.Parallel()

		res := api.raw(http.MethodPost, "/api/v1/ssh-keys", []byte("{"), map[string]string{
			"Cookie":         "__Host-session=" + session,
			"Origin":         testOrigin,
			"Sec-Fetch-Site": "same-origin",
			"Content-Type":   "application/json",
		})
		requireProblem(t, res, http.StatusBadRequest, "request.malformed")
	})
}
