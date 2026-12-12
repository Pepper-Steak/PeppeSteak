package main

import (
	"errors"
	"net/http"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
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
	client := newTestAPI(t, withLending(service))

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
