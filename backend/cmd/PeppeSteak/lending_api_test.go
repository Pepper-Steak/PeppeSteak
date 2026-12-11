package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const (
	userBorrower  = `"borrower":{"kind":"user","id":"dev-alice"}`
	aliceLending  = "/borrowers/dev-alice/lending"
	bobLending    = "/borrowers/dev-bob/lending"
	labLending    = "/borrowers/lab/lending"
	notFoundCode  = "borrower.not_found"
	noLendingCode = "lending.not_found"
	lendingBody   = `{
` + userBorrower + `,
"expiresAt":"2030-01-02T00:00:00Z",
"limits":{"cpuCores":2,"memoryMiB":2048,"storageGiB":20,"instanceCount":2,"publicNameCount":0}
}`
)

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
		Borrowers: map[string]appactor.BorrowerReference{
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

	target := openapi.OperationTarget{Type: openapi.OperationTargetTypeLending, Id: id}
	if operation.Id == "" || operation.Target != target || operation.LendingId != id ||
		operation.Kind != kind ||
		operation.Status != openapi.OperationStatusPending ||
		operation.RequestedBy == nil || *operation.RequestedBy != "dev-owner" ||
		operation.Failure != nil ||
		operation.CreatedAt.IsZero() || !operation.UpdatedAt.Equal(operation.CreatedAt) {
		t.Fatalf("operation = %+v", operation)
	}

	if len(operation.Steps) == 0 {
		t.Fatal("operation has no steps")
	}

	for _, step := range operation.Steps {
		if !step.Name.Valid() || step.Status != openapi.OperationStepStatusPending {
			t.Fatalf("step = %+v", step)
		}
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
		{session: api.alice, path: aliceLending}, {session: api.owner, path: "/admin/lendings/" + loan.Id},
	} {
		res := api.request(test.session, http.MethodGet, test.path, "", "")

		var got openapi.Lending
		res.json(t, &got)

		if res.status != http.StatusOK || got != loan {
			t.Fatalf("get = %d %+v", res.status, got)
		}
	}

	missing := api.request(api.bob, http.MethodGet, bobLending, "", "")
	requireProblem(t, missing, http.StatusNotFound, noLendingCode)

	for _, session := range []string{api.bob, api.owner} {
		other := api.request(session, http.MethodGet, aliceLending, "", "")
		requireProblem(t, other, http.StatusNotFound, notFoundCode)
	}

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

	res := api.request(api.alice, http.MethodGet, aliceLending, "", "")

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
	aliceSession := api.login("dev-alice")
	body := map[string]any{
		"borrower":  map[string]string{"kind": "user", "id": "dev-alice"},
		"expiresAt": time.Now().UTC().Add(24 * time.Hour),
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

	alice := openapi.BorrowerRef{Kind: openapi.BorrowerKindUser, Id: "dev-alice"}
	if lending.Id == "" || lending.Borrower != alice || lending.Status != openapi.Active {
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

	mine := api.as(aliceSession, http.MethodGet, aliceLending, nil)
	if mine.status != http.StatusOK {
		t.Fatalf("mine = %d %s", mine.status, mine.body)
	}

	var ownLending openapi.Lending
	mine.json(t, &ownLending)

	if ownLending.Id != lending.Id || ownLending.Borrower != alice {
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

	if storedOperation.Id != operation.Id || storedOperation.Target.Id != lending.Id ||
		storedOperation.Borrower != alice || storedOperation.Status != openapi.OperationStatusPending ||
		len(storedOperation.Steps) != len(operation.Steps) {
		t.Fatalf("stored operation = %+v", storedOperation)
	}

	// 貸し手が始めた一時停止は、その貸出の借り手にも見える。他の借り手には見えない。
	borrowerView := api.as(aliceSession, http.MethodGet, "/operations/"+operation.Id, nil)
	if borrowerView.status != http.StatusOK {
		t.Fatalf("borrower view = %d %s", borrowerView.status, borrowerView.body)
	}

	otherCaller := api.as(api.login("dev-bob"), http.MethodGet, "/operations/"+operation.Id, nil)
	requireProblem(t, otherCaller, http.StatusNotFound, "operation.not_found")

	missing := api.as(owner, http.MethodGet, "/operations/missing", nil)
	requireProblem(t, missing, http.StatusNotFound, "operation.not_found")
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

	unauthenticated := api.request("", http.MethodGet, aliceLending, "", "")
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
		field  string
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
			code:   notFoundCode,
		},
		{
			name:   "user as organization",
			body:   strings.ReplaceAll(lendingBody, `"kind":"user"`, `"kind":"organization"`),
			status: http.StatusNotFound,
			code:   notFoundCode,
		},
		{
			name:   "unknown borrower kind",
			body:   strings.ReplaceAll(lendingBody, `"kind":"user"`, `"kind":"team"`),
			status: http.StatusUnprocessableEntity,
			code:   "lending.invalid_borrower",
		},
		{
			name:   "missing borrower kind",
			body:   strings.ReplaceAll(lendingBody, `"kind":"user",`, ""),
			status: http.StatusUnprocessableEntity,
			code:   "request.required_field",
			field:  "borrower.kind",
		},
		{
			name:   "legacy borrower id",
			body:   strings.ReplaceAll(lendingBody, userBorrower, `"borrowerId":"dev-alice"`),
			status: http.StatusUnprocessableEntity,
			code:   "request.required_field",
			field:  "borrower",
		},
		{
			name:   "missing zero field",
			body:   strings.ReplaceAll(lendingBody, `,"publicNameCount":0`, ""),
			status: http.StatusUnprocessableEntity,
			code:   "request.required_field",
			field:  "limits.publicNameCount",
		},
		{
			name:   "null zero field",
			body:   strings.ReplaceAll(lendingBody, `"publicNameCount":0`, `"publicNameCount":null`),
			status: http.StatusUnprocessableEntity,
			code:   "request.required_field",
			field:  "limits.publicNameCount",
		},
		{
			name:   "null borrower",
			body:   strings.Replace(lendingBody, userBorrower, `"borrower":null`, 1),
			status: http.StatusUnprocessableEntity,
			code:   "request.required_field",
			field:  "borrower.kind",
		},
		{
			name:   "null body",
			body:   "null",
			status: http.StatusUnprocessableEntity,
			code:   "request.required_field",
			field:  "borrower",
		},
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

			problem := requireProblem(t, res, test.status, test.code)
			if test.field != "" &&
				(len(problem.Errors) != 1 || problem.Errors[0].Field != test.field) {
				t.Fatalf("problem fields = %+v, want only %q", problem.Errors, test.field)
			}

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
	organizationBody := strings.ReplaceAll(
		lendingBody,
		userBorrower,
		`"borrower":{"kind":"organization","id":"lab"}`,
	)
	loan := api.create(t, organizationBody)

	outsider := api.request(api.alice, http.MethodGet, labLending, "", "")
	requireProblem(t, outsider, http.StatusNotFound, notFoundCode)

	api.access.Memberships["dev-alice"] = []lendingtest.Membership{
		{OrganizationID: "lab", ValidUntil: loan.ExpiresAt},
	}

	personal := api.request(api.alice, http.MethodGet, aliceLending, "", "")
	requireProblem(t, personal, http.StatusNotFound, noLendingCode)

	own := api.create(t, lendingBody)

	// 個人と組織の貸出を両方使える人は、借り手ごとに1つずつ引ける。
	for _, test := range []struct {
		path string
		want openapi.Lending
	}{
		{path: labLending, want: loan}, {path: aliceLending, want: own},
	} {
		res := api.request(api.alice, http.MethodGet, test.path, "", "")

		var got openapi.Lending
		res.json(t, &got)

		if res.status != http.StatusOK || got != test.want {
			t.Fatalf("%s = %d %+v", test.path, res.status, got)
		}
	}

	organization := openapi.BorrowerRef{Kind: openapi.BorrowerKindOrganization, Id: "lab"}
	if loan.Borrower != organization {
		t.Fatalf("organization borrower = %+v", loan.Borrower)
	}

	nonMember := api.request(api.bob, http.MethodGet, labLending, "", "")
	requireProblem(t, nonMember, http.StatusNotFound, notFoundCode)
}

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
		name    string
		session string
		path    string
		body    string
		status  int
		code    string
	}{
		{
			name:    "borrower",
			session: api.alice,
			path:    path,
			body:    `{"expiresAt":"` + extended + `"}`,
			status:  http.StatusForbidden,
			code:    "auth.owner_required",
		},
		{
			name:    "unknown",
			session: api.owner,
			path:    "/admin/lendings/missing",
			body:    `{"expiresAt":"` + extended + `"}`,
			status:  http.StatusNotFound,
			code:    noLendingCode,
		},
		{
			name:    "past expiry",
			session: api.owner,
			path:    path,
			body:    `{"expiresAt":"2029-12-31T00:00:00Z"}`,
			status:  http.StatusUnprocessableEntity,
			code:    "lending.expires_at_not_future",
		},
		{
			name:    "malformed",
			session: api.owner,
			path:    path,
			body:    `{`,
			status:  http.StatusBadRequest,
			code:    "request.malformed",
		},
		{
			name:    "empty",
			session: api.owner,
			path:    path,
			body:    `{}`,
			status:  http.StatusUnprocessableEntity,
			code:    "lending.no_changes",
		},
	} {
		res := api.request(test.session, http.MethodPatch, test.path, test.body, "")
		requireProblem(t, res, test.status, test.code)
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

	api := newLendingAPI(t)
	loan := api.create(t, lendingBody)
	path := "/admin/lendings/" + loan.Id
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
		res := api.request(api.owner, http.MethodPatch, path, test.body, "")

		problem := requireProblem(t, res, http.StatusUnprocessableEntity, "request.required_field")
		if len(problem.Errors) != 1 || problem.Errors[0].Field != test.field {
			t.Fatalf("problem fields = %+v, want only %q", problem.Errors, test.field)
		}
	}

	got := api.request(api.owner, http.MethodGet, path, "", "")

	var fetched openapi.Lending

	got.json(t, &fetched)

	if got.status != http.StatusOK || !fetched.ExpiresAt.Equal(loan.ExpiresAt) ||
		fetched.Limits != loan.Limits {
		t.Fatalf("invalid update changed lending = %d %s", got.status, got.body)
	}

	for _, publicNames := range []int{2, 0} {
		body := fmt.Sprintf(
			`{"limits":{"cpuCores":2,"memoryMiB":2048,"storageGiB":20,"instanceCount":2,"publicNameCount":%d}}`,
			publicNames,
		)
		res := api.request(api.owner, http.MethodPatch, path, body, "")

		var updated openapi.Lending

		res.json(t, &updated)

		if res.status != http.StatusOK || updated.Limits.PublicNameCount != publicNames {
			t.Fatalf("publicNameCount %d = %d %s", publicNames, res.status, res.body)
		}
	}
}

func TestLendingAPIUpdateUsesSQLiteAdapters(t *testing.T) {
	t.Parallel()

	api := newAPIClient(t)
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
