package main

import (
	"bytes"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const lendingBody = `{
"borrowerId":"dev-alice",
"expiresAt":"2030-01-02T00:00:00Z",
"limits":{"cpuCores":2,"memoryMiB":2048,"storageGiB":20,"instanceCount":2,"publicNameCount":0}
}`

var errLendingStorage = errors.New("secret database connection details")

type lendingAPI struct {
	client *apiClient
	store  *lendingtest.Store
	access *lendingtest.Access
	owner  string
	alice  string
	bob    string
}

func newLendingAPI(t *testing.T) lendingAPI {
	t.Helper()

	store := lendingtest.NewStore()
	access := &lendingtest.Access{
		Profiles: map[string]identity.MeView{
			"dev-owner": {ID: "dev-owner", Role: "owner"},
			"dev-alice": {ID: "dev-alice", Role: "borrower"},
			"dev-bob":   {ID: "dev-bob", Role: "borrower"},
		},
		Borrowers: map[string]identity.BorrowerReference{
			"dev-alice": {
				UserID: "dev-alice",
			},
			"dev-bob": {UserID: "dev-bob"},
			"lab":     {OrganizationID: "lab"},
		},
		Memberships: map[string][]lendingtest.Membership{},
	}
	clock := &lendingtest.Clock{Time: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)}
	service := app.NewService(store, access, clock, &lendingtest.IDs{}, nil)
	client := newAPIClientWithLending(t, service)

	return lendingAPI{
		client: client,
		store:  store,
		access: access,
		owner: client.login(
			"dev-owner",
		),
		alice: client.login("dev-alice"),
		bob:   client.login("dev-bob"),
	}
}

func (a *lendingAPI) request(session, method, path, body, key string) response {
	a.client.t.Helper()

	headers := map[string]string{
		"Cookie": "__Host-session=" + session, "Origin": testOrigin,
		"Sec-Fetch-Site": "same-origin", "Content-Type": "application/json",
	}
	if key != "" {
		headers["Idempotency-Key"] = key
	}

	return a.client.raw(method, "/api/v1"+path, []byte(body), headers)
}

func (a *lendingAPI) create(t *testing.T, body string) openapi.Lending {
	t.Helper()

	res := a.request(a.owner, http.MethodPost, "/admin/lendings", body, "")
	if res.status != http.StatusCreated {
		t.Fatalf("create = %d %s", res.status, res.body)
	}

	var lending openapi.Lending

	res.json(t, &lending)

	if lending.Id == "" || lending.Status != openapi.Active || lending.Usage.CpuCores != 0 {
		t.Fatalf("lending = %+v", lending)
	}

	return lending
}

func requireAccepted(
	t *testing.T,
	res response,
	id string,
	kind openapi.OperationKind,
) {
	t.Helper()

	if res.status != http.StatusAccepted || res.header.Get("Content-Type") != "application/json" {
		t.Fatalf("accepted = %d %s", res.status, res.body)
	}

	var operation openapi.Operation

	res.json(t, &operation)

	if operation.Id == "" || operation.TargetId == nil || *operation.TargetId != id ||
		operation.Kind != kind ||
		string(operation.Status) != "pending" ||
		operation.Steps == nil ||
		len(operation.Steps) != 0 ||
		operation.CreatedAt.IsZero() {
		t.Fatalf("operation = %+v", operation)
	}

	if res.header.Get("Location") != "/api/v1/operations/"+operation.Id {
		t.Fatalf("Location = %q", res.header.Get("Location"))
	}
}

func TestLendingAPILifecycle(t *testing.T) {
	t.Parallel()

	api := newLendingAPI(t)

	list := api.request(api.owner, http.MethodGet, "/admin/lendings", "", "")
	if list.status != http.StatusOK || strings.TrimSpace(string(list.body)) != `{"items":[]}` {
		t.Fatalf("empty list = %d %s", list.status, list.body)
	}

	loan := api.create(t, lendingBody)
	for _, test := range []struct {
		session string
		path    string
	}{
		{session: api.alice, path: "/me/lending"}, {session: api.owner, path: "/admin/lendings/" + loan.Id},
	} {
		res := api.request(test.session, http.MethodGet, test.path, "", "")

		var got openapi.Lending
		res.json(t, &got)

		if res.status != http.StatusOK || got != loan {
			t.Fatalf("get = %d %+v", res.status, got)
		}
	}

	missing := api.request(api.bob, http.MethodGet, "/me/lending", "", "")
	requireProblem(t, missing, http.StatusNotFound, "lending.not_found")

	duplicate := api.request(api.owner, http.MethodPost, "/admin/lendings", lendingBody, "")
	requireProblem(t, duplicate, http.StatusConflict, "lending.already_exists")

	path := "/admin/lendings/" + loan.Id
	paused := api.request(api.owner, http.MethodPost, path+"/pause", "", "pause-key")
	requireAccepted(t, paused, loan.Id, openapi.PauseLending)

	replay := api.request(api.owner, http.MethodPost, path+"/pause", "", "pause-key")
	requireAccepted(t, replay, loan.Id, openapi.PauseLending)
	if replay.status != paused.status || !bytes.Equal(replay.body, paused.body) ||
		replay.header.Get("Location") != paused.header.Get("Location") {
		t.Fatal("replay differs")
	}

	mismatch := api.request(api.owner, http.MethodPost, path+"/resume", "", "pause-key")
	requireProblem(t, mismatch, http.StatusUnprocessableEntity, "request.idempotency_mismatch")

	busy := api.request(api.owner, http.MethodPost, path+"/resume", "", "resume-key")
	requireProblem(t, busy, http.StatusConflict, "lending.operation_in_progress")

	// 外部操作の完了は Worker の責任。ここでは fake の進行中フラグを解放する。
	api.store.Busy[domain.ID(loan.Id)] = false
	resumed := api.request(api.owner, http.MethodPost, path+"/resume", "", "resume-key")
	requireAccepted(t, resumed, loan.Id, openapi.ResumeLending)
	api.store.Busy[domain.ID(loan.Id)] = false
	terminated := api.request(api.owner, http.MethodPost, path+"/terminate", "", "terminate-key")
	requireAccepted(t, terminated, loan.Id, openapi.TerminateLending)

	res := api.request(api.alice, http.MethodGet, "/me/lending", "", "")

	var got openapi.Lending
	res.json(t, &got)

	if res.status != http.StatusOK || got.Status != openapi.Terminating {
		t.Fatalf("terminating = %d %+v", res.status, got)
	}
}

func TestLendingAPIUsesSQLiteAdapters(t *testing.T) {
	t.Parallel()

	api := newAPIClient(t)
	owner := api.login("dev-owner")
	alice := api.login("dev-alice")
	body := map[string]any{
		"borrowerId": "dev-alice",
		"expiresAt":  time.Now().UTC().Add(24 * time.Hour),
		"limits": map[string]int{
			"cpuCores": 2, "memoryMiB": 2048, "storageGiB": 20,
			"instanceCount": 2, "publicNameCount": 0,
		},
	}

	created := api.as(owner, http.MethodPost, "/admin/lendings", body)
	if created.status != http.StatusCreated {
		t.Fatalf("create = %d %s", created.status, created.body)
	}

	var lending openapi.Lending
	created.json(t, &lending)

	if lending.Id == "" || lending.BorrowerId != "dev-alice" || lending.Status != openapi.Active {
		t.Fatalf("created lending = %+v", lending)
	}

	list := api.as(owner, http.MethodGet, "/admin/lendings", nil)
	if list.status != http.StatusOK {
		t.Fatalf("list = %d %s", list.status, list.body)
	}

	var lendings openapi.LendingList
	list.json(t, &lendings)

	if len(lendings.Items) != 1 || lendings.Items[0].Id != lending.Id {
		t.Fatalf("listed lendings = %+v", lendings.Items)
	}

	mine := api.as(alice, http.MethodGet, "/me/lending", nil)
	if mine.status != http.StatusOK {
		t.Fatalf("mine = %d %s", mine.status, mine.body)
	}

	var ownLending openapi.Lending
	mine.json(t, &ownLending)

	if ownLending.Id != lending.Id || ownLending.BorrowerId != "dev-alice" {
		t.Fatalf("my lending = %+v", ownLending)
	}

	detail := api.as(owner, http.MethodGet, "/admin/lendings/"+lending.Id, nil)
	if detail.status != http.StatusOK {
		t.Fatalf("detail = %d %s", detail.status, detail.body)
	}

	changeHeaders := map[string]string{
		"Cookie":          "__Host-session=" + owner,
		"Origin":          testOrigin,
		"Sec-Fetch-Site":  "same-origin",
		"Idempotency-Key": "sqlite-pause-key",
	}

	pause := api.raw(
		http.MethodPost,
		"/api/v1/admin/lendings/"+lending.Id+"/pause",
		nil,
		changeHeaders,
	)
	if pause.status != http.StatusAccepted {
		t.Fatalf("pause = %d %s", pause.status, pause.body)
	}

	var operation openapi.Operation
	pause.json(t, &operation)

	if operation.Id == "" || pause.header.Get("Location") != "/api/v1/operations/"+operation.Id {
		t.Fatalf("pause operation = %+v, Location %q", operation, pause.header.Get("Location"))
	}

	operationResponse := api.as(owner, http.MethodGet, "/operations/"+operation.Id, nil)
	if operationResponse.status != http.StatusOK {
		t.Fatalf("get operation = %d %s", operationResponse.status, operationResponse.body)
	}

	var storedOperation openapi.Operation
	operationResponse.json(t, &storedOperation)

	if storedOperation.Id != operation.Id || storedOperation.TargetId == nil ||
		*storedOperation.TargetId != lending.Id || storedOperation.Status != openapi.OperationStatusPending {
		t.Fatalf("stored operation = %+v", storedOperation)
	}

	otherCaller := api.as(alice, http.MethodGet, "/operations/"+operation.Id, nil)
	requireProblem(t, otherCaller, http.StatusNotFound, "lending.not_found")
}

func TestLendingAPIAuthenticationAndAuthorization(t *testing.T) {
	t.Parallel()

	api := newLendingAPI(t)
	for _, test := range []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/admin/lendings"},
		{method: http.MethodGet, path: "/admin/lendings/missing"},
		{method: http.MethodPost, path: "/admin/lendings", body: lendingBody},
		{method: http.MethodPost, path: "/admin/lendings/missing/pause"},
		{method: http.MethodPost, path: "/admin/lendings/missing/resume"},
		{method: http.MethodPost, path: "/admin/lendings/missing/terminate"},
	} {
		unauthenticated := api.request("", test.method, test.path, test.body, "test-key")
		requireProblem(t, unauthenticated, http.StatusUnauthorized, "auth.unauthenticated")

		forbidden := api.request(api.alice, test.method, test.path, test.body, "test-key")
		requireProblem(t, forbidden, http.StatusForbidden, "auth.owner_required")
	}

	unauthenticated := api.request("", http.MethodGet, "/me/lending", "", "")
	requireProblem(t, unauthenticated, http.StatusUnauthorized, "auth.unauthenticated")

	csrf := api.client.raw(
		http.MethodPost,
		"/api/v1/admin/lendings",
		[]byte(lendingBody),
		map[string]string{
			"Cookie":         "__Host-session=" + api.owner,
			"Origin":         testOrigin,
			"Sec-Fetch-Site": "same-site",
		},
	)
	requireProblem(t, csrf, http.StatusForbidden, "request.cross_origin")
}

func TestLendingAPIValidation(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{name: "malformed", body: "{", status: http.StatusBadRequest, code: "request.malformed"},
		{
			name:   "invalid time",
			body:   strings.ReplaceAll(lendingBody, "2030-01-02T00:00:00Z", "bad"),
			status: http.StatusBadRequest,
			code:   "request.malformed",
		},
		{
			name:   "expiry",
			body:   strings.ReplaceAll(lendingBody, "2030-01-02", "2030-01-01"),
			status: http.StatusUnprocessableEntity,
			code:   "lending.invalid_expiry",
		},
		{
			name:   "cpu",
			body:   strings.ReplaceAll(lendingBody, `"cpuCores":2`, `"cpuCores":0`),
			status: http.StatusUnprocessableEntity,
			code:   "lending.invalid_limits",
		},
		{
			name:   "unknown borrower",
			body:   strings.ReplaceAll(lendingBody, "dev-alice", "missing"),
			status: http.StatusNotFound,
			code:   "borrower.not_found",
		},
		{
			name:   "missing zero field",
			body:   strings.ReplaceAll(lendingBody, `,"publicNameCount":0`, ""),
			status: http.StatusUnprocessableEntity,
			code:   "request.required_field",
		},
		{
			name:   "null zero field",
			body:   strings.ReplaceAll(lendingBody, `"publicNameCount":0`, `"publicNameCount":null`),
			status: http.StatusUnprocessableEntity,
			code:   "request.required_field",
		},
		{name: "null body", body: "null", status: http.StatusUnprocessableEntity, code: "request.required_field"},
		{
			name:   "large body",
			body:   strings.Repeat(" ", (1<<20)+1),
			status: http.StatusRequestEntityTooLarge,
			code:   "request.body_too_large",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			api := newLendingAPI(t)
			res := api.request(api.owner, http.MethodPost, "/admin/lendings", test.body, "")
			requireProblem(t, res, test.status, test.code)

			if len(api.store.Lendings) != 0 {
				t.Fatal("invalid request changed state")
			}
		})
	}
}

func TestLendingAPIActionErrors(t *testing.T) {
	t.Parallel()

	api := newLendingAPI(t)

	loan := api.create(t, lendingBody)
	for _, test := range []struct {
		path   string
		key    string
		status int
		code   string
	}{
		{path: "/admin/lendings/missing/pause", key: "valid-key", status: http.StatusNotFound, code: "lending.not_found"},
		{path: "/admin/lendings/" + loan.Id + "/pause", status: http.StatusBadRequest, code: "request.malformed"},
		{
			path:   "/admin/lendings/" + loan.Id + "/pause",
			key:    "short",
			status: http.StatusUnprocessableEntity,
			code:   "request.invalid_idempotency_key",
		},
		{
			path:   "/admin/lendings/" + loan.Id + "/resume",
			key:    "valid-key",
			status: http.StatusConflict,
			code:   "lending.invalid_transition",
		},
	} {
		res := api.request(api.owner, http.MethodPost, test.path, "", test.key)
		requireProblem(t, res, test.status, test.code)
	}

	api.store.FailAt, api.store.Failure, api.store.FailuresLeft = "commit", domain.ErrVersionConflict, 3
	conflict := api.request(
		api.owner,
		http.MethodPost,
		"/admin/lendings/"+loan.Id+"/pause",
		"",
		"conflict-key",
	)
	requireProblem(t, conflict, http.StatusConflict, "request.concurrent_update")

	api.store.FailAt, api.store.Failure, api.store.FailuresLeft = "receipt", errLendingStorage, 1
	failed := api.request(
		api.owner,
		http.MethodPost,
		"/admin/lendings/"+loan.Id+"/pause",
		"",
		"failure-key",
	)
	requireProblem(t, failed, http.StatusInternalServerError, "internal")

	if strings.Contains(string(failed.body), "secret") || len(api.store.Receipts) != 0 {
		t.Fatal("failure leaked data or committed")
	}
}

func TestLendingAPIOrganizations(t *testing.T) {
	t.Parallel()

	api := newLendingAPI(t)
	loan := api.create(t, strings.ReplaceAll(lendingBody, "dev-alice", "lab"))
	missing := api.request(api.alice, http.MethodGet, "/me/lending", "", "")
	requireProblem(t, missing, http.StatusNotFound, "lending.not_found")

	api.access.Memberships["dev-alice"] = []lendingtest.Membership{
		{OrganizationID: "lab", ValidUntil: loan.ExpiresAt},
	}

	res := api.request(api.alice, http.MethodGet, "/me/lending", "", "")
	if res.status != http.StatusOK {
		t.Fatalf("organization = %d %s", res.status, res.body)
	}

	api.create(t, lendingBody)
	conflict := api.request(api.alice, http.MethodGet, "/me/lending", "", "")
	requireProblem(t, conflict, http.StatusConflict, "lending.multiple_matches")
}
