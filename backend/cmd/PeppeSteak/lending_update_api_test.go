package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

func TestLendingAPIUpdate(t *testing.T) {
	t.Parallel()

	api := newLendingAPI(t)
	loan := api.create(t, lendingBody)
	path := "/admin/lendings/" + loan.Id

	extended := "2031-02-03T04:05:06Z"
	res := api.request(api.owner, http.MethodPatch, path, `{"expiresAt":"`+extended+`"}`, "")

	var updated openapi.Lending

	res.json(t, &updated)

	if res.status != http.StatusOK || updated.Id != loan.Id ||
		!updated.ExpiresAt.Equal(time.Date(2031, 2, 3, 4, 5, 6, 0, time.UTC)) ||
		updated.Limits != loan.Limits || updated.Status != openapi.Active {
		t.Fatalf("extend = %d %s", res.status, res.body)
	}

	got := api.request(api.owner, http.MethodGet, path, "", "")

	var fetched openapi.Lending

	got.json(t, &fetched)

	if got.status != http.StatusOK || fetched != updated {
		t.Fatalf("get after update = %d %s", got.status, got.body)
	}

	limits := api.request(
		api.owner,
		http.MethodPatch,
		path,
		`{"limits":{"cpuCores":4,"memoryMiB":4096,"storageGiB":40,"instanceCount":3,"publicNameCount":2}}`,
		"",
	)

	var resized openapi.Lending

	limits.json(t, &resized)

	wantLimits := openapi.Quota{
		CpuCores: 4, MemoryMiB: 4096, StorageGiB: 40, InstanceCount: 3, PublicNameCount: 2,
	}
	if limits.status != http.StatusOK || resized.Limits != wantLimits ||
		!resized.ExpiresAt.Equal(updated.ExpiresAt) {
		t.Fatalf("limits = %d %s", limits.status, limits.body)
	}

	for _, test := range []struct {
		name     string
		borrower bool
		path     string
		body     string
		status   int
		code     string
	}{
		{
			name:     "borrower",
			borrower: true,
			path:     "/admin/lendings/{lending}",
			body:     `{"expiresAt":"` + extended + `"}`,
			status:   http.StatusForbidden,
			code:     "auth.owner_required",
		},
		{
			name:   "unknown",
			path:   "/admin/lendings/missing",
			body:   `{"expiresAt":"` + extended + `"}`,
			status: http.StatusNotFound,
			code:   noLendingCode,
		},
		{
			name:   "past expiry",
			path:   "/admin/lendings/{lending}",
			body:   `{"expiresAt":"2029-12-31T00:00:00Z"}`,
			status: http.StatusUnprocessableEntity,
			code:   "lending.expires_at_not_future",
		},
		{
			name:   "malformed",
			path:   "/admin/lendings/{lending}",
			body:   `{`,
			status: http.StatusBadRequest,
			code:   "request.malformed",
		},
		{
			name:   "empty",
			path:   "/admin/lendings/{lending}",
			body:   `{}`,
			status: http.StatusUnprocessableEntity,
			code:   "lending.no_changes",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			caseAPI := newLendingAPI(t)
			caseLoan := caseAPI.create(t, lendingBody)

			session := caseAPI.owner
			if test.borrower {
				session = caseAPI.alice
			}

			casePath := strings.ReplaceAll(test.path, "{lending}", caseLoan.Id)
			res := caseAPI.request(session, http.MethodPatch, casePath, test.body, "")
			requireProblem(t, res, test.status, test.code)

			got := caseAPI.request(
				caseAPI.owner,
				http.MethodGet,
				"/admin/lendings/"+caseLoan.Id,
				"",
				"",
			)

			var unchanged openapi.Lending
			got.json(t, &unchanged)

			if got.status != http.StatusOK || unchanged != caseLoan {
				t.Fatalf("rejected update changed lending = %d %s", got.status, got.body)
			}
		})
	}

	unauthenticated := api.client.raw(
		http.MethodPatch,
		"/api/v1"+path,
		[]byte(`{}`),
		map[string]string{
			"Origin":         testOrigin,
			"Sec-Fetch-Site": "same-origin",
			"Content-Type":   "application/json",
		},
	)
	requireProblem(t, unauthenticated, http.StatusUnauthorized, "auth.unauthenticated")

	api.store.Busy[domain.ID(loan.Id)] = false
	terminated := api.request(api.owner, http.MethodPost, path+"/terminate", "", "terminate-key")
	requireAccepted(t, terminated, loan.Id, openapi.TerminateLending)

	after := api.request(api.owner, http.MethodPatch, path, `{"expiresAt":"`+extended+`"}`, "")
	requireProblem(t, after, http.StatusConflict, "lending.not_modifiable")
}

func TestLendingAPIUpdateValidation(t *testing.T) {
	t.Parallel()

	otherLimits := `{"cpuCores":4,"memoryMiB":4096,"storageGiB":40,"instanceCount":3,"publicNameCount":2}`

	for _, test := range []struct {
		name  string
		body  string
		field string
	}{
		{
			name:  "limits without publicNameCount",
			body:  `{"limits":{"cpuCores":4,"memoryMiB":4096,"storageGiB":40,"instanceCount":3}}`,
			field: "limits.publicNameCount",
		},
		{
			name: "limits with null publicNameCount",
			body: `{"limits":{"cpuCores":4,"memoryMiB":4096,"storageGiB":40,` +
				`"instanceCount":3,"publicNameCount":null}}`,
			field: "limits.publicNameCount",
		},
		{
			name:  "null limits with expiry",
			body:  `{"expiresAt":"2031-02-03T04:05:06Z","limits":null}`,
			field: "limits.cpuCores",
		},
		{
			name:  "null expiry with limits",
			body:  `{"expiresAt":null,"limits":` + otherLimits + `}`,
			field: "expiresAt",
		},
		{name: "null expiry", body: `{"expiresAt":null}`, field: "expiresAt"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			caseAPI := newLendingAPI(t)
			caseLoan := caseAPI.create(t, lendingBody)
			path := "/admin/lendings/" + caseLoan.Id
			res := caseAPI.request(caseAPI.owner, http.MethodPatch, path, test.body, "")

			problem := requireProblem(
				t,
				res,
				http.StatusUnprocessableEntity,
				"request.required_field",
			)
			if len(problem.Errors) != 1 || problem.Errors[0].Field != test.field {
				t.Fatalf("problem fields = %+v, want only %q", problem.Errors, test.field)
			}

			unchangedResponse := caseAPI.request(
				caseAPI.owner,
				http.MethodGet,
				path,
				"",
				"",
			)

			var unchanged openapi.Lending
			unchangedResponse.json(t, &unchanged)

			if unchangedResponse.status != http.StatusOK || unchanged != caseLoan {
				t.Fatalf(
					"invalid update changed lending = %d %s",
					unchangedResponse.status,
					unchangedResponse.body,
				)
			}
		})
	}

	for _, testCase := range []struct {
		name  string
		count int
	}{{"positive quota", 2}, {"zero quota", 0}} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			caseAPI := newLendingAPI(t)
			caseLoan := caseAPI.create(t, lendingBody)
			body := fmt.Sprintf(
				`{"limits":{"cpuCores":2,"memoryMiB":2048,"storageGiB":20,"instanceCount":2,"publicNameCount":%d}}`,
				testCase.count,
			)
			res := caseAPI.request(
				caseAPI.owner,
				http.MethodPatch,
				"/admin/lendings/"+caseLoan.Id,
				body,
				"",
			)

			var updated openapi.Lending

			res.json(t, &updated)

			if res.status != http.StatusOK || updated.Limits.PublicNameCount != testCase.count {
				t.Fatalf("publicNameCount %d = %d %s", testCase.count, res.status, res.body)
			}
		})
	}
}

func TestLendingAPIUpdateUsesSQLiteAdapters(t *testing.T) {
	t.Parallel()

	api := newTestAPI(t)
	owner := api.login("dev-owner")

	created := api.as(owner, http.MethodPost, "/admin/lendings", map[string]any{
		"borrower":  map[string]string{"kind": "user", "id": "dev-alice"},
		"expiresAt": time.Now().UTC().Add(24 * time.Hour),
		"limits": map[string]int{
			"cpuCores": 2, "memoryMiB": 2048, "storageGiB": 20,
			"instanceCount": 2, "publicNameCount": 0,
		},
	})
	if created.status != http.StatusCreated {
		t.Fatalf("create = %d %s", created.status, created.body)
	}

	var lending openapi.Lending

	created.json(t, &lending)

	expiry := time.Now().UTC().Add(72 * time.Hour).Truncate(time.Second)
	patch := api.as(owner, http.MethodPatch, "/admin/lendings/"+lending.Id, map[string]any{
		"expiresAt": expiry,
		"limits": map[string]int{
			"cpuCores": 4, "memoryMiB": 4096, "storageGiB": 40,
			"instanceCount": 4, "publicNameCount": 1,
		},
	})

	var updated openapi.Lending
	patch.json(t, &updated)

	if patch.status != http.StatusOK || !updated.ExpiresAt.Equal(expiry) ||
		updated.Limits.CpuCores != 4 {
		t.Fatalf("patch = %d %s", patch.status, patch.body)
	}

	detail := api.as(owner, http.MethodGet, "/admin/lendings/"+lending.Id, nil)

	var fetched openapi.Lending
	detail.json(t, &fetched)

	if detail.status != http.StatusOK || fetched != updated {
		t.Fatalf("detail = %d %s", detail.status, detail.body)
	}
}
