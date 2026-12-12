package main

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthentication(t *testing.T) {
	t.Parallel()

	api := newTestAPI(t)

	t.Run("no session", func(t *testing.T) {
		t.Parallel()

		res := api.raw(http.MethodGet, "/api/v1/ssh-keys", nil, nil)
		requireProblem(t, res, http.StatusUnauthorized, "auth.unauthenticated")
	})

	t.Run("unknown session", func(t *testing.T) {
		t.Parallel()

		requireProblem(
			t,
			api.as("forged", http.MethodGet, "/me", nil),
			http.StatusUnauthorized,
			"auth.unauthenticated",
		)
	})

	t.Run("unknown path also needs a session", func(t *testing.T) {
		t.Parallel()

		res := api.raw(http.MethodGet, "/api/v1/no-such-route", nil, nil)
		requireProblem(t, res, http.StatusUnauthorized, "auth.unauthenticated")
	})

	t.Run("state-changing unknown path also needs a session", func(t *testing.T) {
		t.Parallel()

		res := api.raw(http.MethodPost, "/api/v1/no-such-route", nil, nil)
		requireProblem(t, res, http.StatusUnauthorized, "auth.unauthenticated")
	})

	t.Run("dev login of an unknown user", func(t *testing.T) {
		t.Parallel()

		res := api.raw(
			http.MethodPost,
			"/dev/login/nobody",
			nil,
			map[string]string{
				"Origin":         testOrigin,
				"Sec-Fetch-Site": "same-origin",
			},
		)
		if res.status != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", res.status)
		}
	})

	t.Run("dev login rejects a cross-origin request", func(t *testing.T) {
		t.Parallel()

		res := api.raw(
			http.MethodPost,
			"/dev/login/dev-owner",
			nil,
			map[string]string{
				"Origin":         "https://foreign.example",
				"Sec-Fetch-Site": "cross-site",
			},
		)
		if res.status != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", res.status)
		}

		if got := res.header.Get("Set-Cookie"); got != "" {
			t.Fatalf("cross-origin login set a cookie: %q", got)
		}
	})

	t.Run("me", func(t *testing.T) {
		t.Parallel()

		res := api.as(api.login("dev-alice"), http.MethodGet, "/me", nil)
		if res.status != http.StatusOK {
			t.Fatalf("status = %d; body %s", res.status, res.body)
		}

		if got := res.header.Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", got)
		}

		type borrower struct {
			Kind              string `json:"kind"`
			ID                string `json:"id"`
			DisplayName       string `json:"displayName"`
			OrganizationAdmin bool   `json:"organizationAdmin"`
		}

		var profile struct {
			ID                    string     `json:"id"`
			Role                  string     `json:"role"`
			CanCreateOrganization bool       `json:"canCreateOrganization"`
			Borrowers             []borrower `json:"borrowers"`
		}

		res.json(t, &profile)

		if profile.ID != "dev-alice" || profile.Role != "borrower" {
			t.Errorf("me = %+v", profile)
		}

		self := borrower{
			Kind: "user", ID: "dev-alice", DisplayName: "dev-alice", OrganizationAdmin: false,
		}
		if len(profile.Borrowers) != 1 || profile.Borrowers[0] != self {
			t.Errorf("borrowers = %+v, want only %+v", profile.Borrowers, self)
		}

		// 組織の経路を持たない個人の借り手は組織を申請でき、false の項目も省略せずに返す。
		for _, field := range []string{`"canCreateOrganization":true`, `"organizationAdmin":false`} {
			if !strings.Contains(string(res.body), field) {
				t.Errorf("body %s does not contain %s", res.body, field)
			}
		}
	})
}

func TestStateChangingRequestsMustBeSameOrigin(t *testing.T) {
	t.Parallel()

	api := newTestAPI(t)
	session := api.login("dev-alice")
	edKey := ed25519Line(t)

	body, err := json.Marshal(map[string]string{"name": "laptop", "publicKey": edKey.line})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		headers map[string]string
	}{
		{name: "no Origin", headers: map[string]string{"Sec-Fetch-Site": "same-origin"}},
		{
			name: "other Origin",
			headers: map[string]string{
				"Origin":         "https://evil.example.test",
				"Sec-Fetch-Site": "same-origin",
			},
		},
		{
			name:    "sibling subdomain (same-site)",
			headers: map[string]string{"Origin": testOrigin, "Sec-Fetch-Site": "same-site"},
		},
		{name: "no Sec-Fetch-Site", headers: map[string]string{"Origin": testOrigin}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			headers := map[string]string{
				"Cookie":       "__Host-session=" + session,
				"Content-Type": "application/json",
			}
			maps.Copy(headers, test.headers)

			res := api.raw(http.MethodPost, "/api/v1/ssh-keys", body, headers)
			requireProblem(t, res, http.StatusForbidden, "request.cross_origin")
		})
	}

	t.Run("nothing was stored", func(t *testing.T) {
		t.Parallel()

		var list struct {
			Items []sshKeyBody `json:"items"`
		}

		api.as(session, http.MethodGet, "/ssh-keys", nil).json(t, &list)

		if len(list.Items) != 0 {
			t.Errorf("items = %+v", list.Items)
		}
	})
}

func TestIsLoopback(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name   string
		listen string
		want   bool
	}{
		{"IPv4 loopback", "127.0.0.1:8080", true},
		{"IPv6 loopback", "[::1]:8080", true},
		{"localhost hostname", "localhost:8080", false},
		{"IPv4 mapped loopback", "[::ffff:127.0.0.1]:8080", true},
		{"unspecified address", "0.0.0.0:8080", false},
		{"empty address", ":8080", false},
		{"private address", "10.0.0.5:8080", false},
		{"malformed address", "garbage", false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := isLoopback(testCase.listen); got != testCase.want {
				t.Errorf("isLoopback(%q) = %v, want %v", testCase.listen, got, testCase.want)
			}
		})
	}
}

func TestDevLoginRequiresDirectLoopbackRequest(t *testing.T) {
	t.Parallel()

	handler := requireDirectLoopback(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	tests := []struct {
		name       string
		remoteAddr string
		header     string
		wantStatus int
	}{
		{
			name:       "direct local request",
			remoteAddr: "127.0.0.1:8080",
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "request from another machine",
			remoteAddr: "192.0.2.8:8080",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "request forwarded by local proxy",
			remoteAddr: "127.0.0.1:8080",
			header:     "X-Forwarded-For",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodPost,
				"http://127.0.0.1:8080/dev/login/dev-owner",
				http.NoBody,
			)

			request.RemoteAddr = test.remoteAddr
			if test.header != "" {
				request.Header.Set(test.header, "203.0.113.5")
			}

			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}
