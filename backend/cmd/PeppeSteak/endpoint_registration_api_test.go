package main

import (
	"bytes"
	"net/http"
	"slices"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const endpointRequest = `{"publicName":"demo","instanceId":"alice-vm","port":8080}`

func TestPublicationRegistrationAcceptance(t *testing.T) {
	t.Parallel()

	fixture := newEndpointRegistrationFixture(t)
	first := fixture.post("alice", "alice", "endpoint-key", endpointRequest)
	operation := assertPublicationAcceptance(t, first, "alice-lease", "user", "alice")
	location := first.header.Get("Location")

	res := fixture.api.as("alice", http.MethodGet, "/operations/"+operation.Id, nil)
	if res.status != http.StatusOK || !bytes.Equal(res.body, first.body) {
		t.Fatalf("polling the accepted operation: %d %s", res.status, res.body)
	}

	res = fixture.api.as("owner", http.MethodGet, "/operations/"+operation.Id, nil)
	if res.status != http.StatusOK {
		t.Fatalf("owner operation status: %d %s", res.status, res.body)
	}

	res = fixture.api.as("bob", http.MethodGet, "/operations/"+operation.Id, nil)
	requireProblem(t, res, http.StatusNotFound, "operation.not_found")

	progress := fixture.store.Data.Operations[operation.Id]
	progress.Status = "running"
	fixture.store.Data.Operations[operation.Id] = progress

	replay := fixture.post("alice", "alice", "endpoint-key", endpointRequest)
	if replay.status != http.StatusAccepted || replay.header.Get("Location") != location ||
		!bytes.Equal(replay.body, first.body) {
		t.Fatalf("replay changed the acceptance: %d %s", replay.status, replay.body)
	}

	res = fixture.post(
		"alice",
		"alice",
		"endpoint-key",
		`{"publicName":"demo","instanceId":"alice-vm","port":443}`,
	)
	requireProblem(t, res, http.StatusUnprocessableEntity, "request.idempotency_mismatch")
	checkPublicationReservation(t, &fixture, operation.Target.Id)
}

func assertPublicationAcceptance(
	t *testing.T,
	res response,
	lendingID, borrowerKind, borrowerID string,
) openapi.Operation {
	t.Helper()

	if res.status != http.StatusAccepted {
		t.Fatalf("registration status: %d %s", res.status, res.body)
	}

	var operation openapi.Operation

	res.json(t, &operation)

	if operation.Kind != "create_endpoint" || operation.Status != "pending" ||
		operation.LendingId != lendingID || operation.Target.Type != "endpoint" ||
		operation.Borrower.Id != borrowerID || string(operation.Borrower.Kind) != borrowerKind ||
		operation.RequestedBy == nil || *operation.RequestedBy != "alice" ||
		operation.Id == "" || operation.Target.Id == "" ||
		res.header.Get("Location") != "/api/v1/operations/"+operation.Id {
		t.Fatalf("unexpected operation acceptance: %s", res.body)
	}

	names := make([]string, 0, len(operation.Steps))
	for _, step := range operation.Steps {
		if step.Status != "pending" {
			t.Fatalf("step must begin pending: %s", res.body)
		}

		names = append(names, string(step.Name))
	}

	if !slices.Equal(
		names,
		[]string{"allow_port", "create_dns_record", "apply_route", "await_certificate"},
	) {
		t.Fatalf("unexpected steps: %v", names)
	}

	return operation
}

func checkPublicationReservation(
	t *testing.T,
	fixture *endpointRegistrationFixture,
	endpointID string,
) {
	t.Helper()

	saved := fixture.store.Data
	endpoint := saved.Endpoints[domain.EndpointID(endpointID)].Endpoint
	state := endpoint.Snapshot()
	lease := saved.Lendings[appactor.BorrowerReference{UserID: "alice"}]

	claim := saved.Names["demo"]
	if len(saved.Operations) != 1 || len(saved.Receipts) != 1 || len(saved.Endpoints) != 1 ||
		len(
			saved.Names,
		) != 1 || lease.Quota.Used != 1 || claim.PublicName().Status() != domain.InUse ||
		claim.LendingID() != lease.ID || state.ActiveOperationID == "" ||
		state.DNS != domain.Pending || state.Route != domain.Pending || state.TLS != domain.Pending ||
		!state.ObservedAt.IsZero() {
		t.Fatalf(
			"registration did not persist a single pending endpoint and reservation: %+v",
			state,
		)
	}
}

func TestPublicationRegistrationAccessAndInput(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, actor, borrower, key, body, code string
		status                                 int
	}{
		{"unauthenticated", "", "alice", "new-key-1", endpointRequest, "auth.unauthenticated", 401},
		{"foreign borrower", "bob", "alice", "new-key-1", endpointRequest, "borrower.not_found", 404},
		{"missing lending", "bob", "bob", "new-key-1", endpointRequest, "lending.not_found", 404},
		{"invalid key", "alice", "alice", "short", endpointRequest, "request.invalid_idempotency_key", 422},
		{
			"foreign VM", "alice", "alice", "new-key-1",
			`{"publicName":"demo","instanceId":"bob-vm","port":80}`, "instance.not_found", 404,
		},
		{
			"previous lending VM", "alice", "alice", "new-key-1",
			`{"publicName":"demo","instanceId":"old-vm","port":80}`, "instance.not_found", 404,
		},
		{
			"missing VM", "alice", "alice", "new-key-1",
			`{"publicName":"demo","instanceId":"missing","port":80}`, "instance.not_found", 404,
		},
		{
			"empty VM ID", "alice", "alice", "new-key-1",
			`{"publicName":"demo","instanceId":"","port":80}`, "instance.invalid_id", 422,
		},
		{
			"bad label", "alice", "alice", "new-key-1",
			`{"publicName":"demo.example","instanceId":"alice-vm","port":80}`, "public_name.invalid", 422,
		},
		{
			"reserved label", "alice", "alice", "new-key-1",
			`{"publicName":"stg","instanceId":"alice-vm","port":80}`, "public_name.reserved", 422,
		},
		{
			"configured reserved label", "alice", "alice", "new-key-1",
			`{"publicName":"custom","instanceId":"alice-vm","port":80}`, "public_name.reserved", 422,
		},
		{
			"port too small", "alice", "alice", "new-key-1",
			`{"publicName":"demo","instanceId":"alice-vm","port":0}`, "endpoint.invalid_port", 422,
		},
		{
			"port too large", "alice", "alice", "new-key-1",
			`{"publicName":"demo","instanceId":"alice-vm","port":65536}`, "endpoint.invalid_port", 422,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fixture := newEndpointRegistrationFixture(t)
			res := fixture.post(testCase.actor, testCase.borrower, testCase.key, testCase.body)
			requireProblem(t, res, testCase.status, testCase.code)
		})
	}
}

func TestPublicationRegistrationOrganization(t *testing.T) {
	t.Parallel()

	fixture := newEndpointRegistrationFixture(t)
	body := `{"publicName":"demo","instanceId":"team-vm","port":443}`
	first := fixture.post("alice", "team", "endpoint-key", body)
	operation := assertPublicationAcceptance(t, first, "team-lease", "organization", "team")

	fixture.access.MemberUntil = fixture.now

	res := fixture.post("alice", "team", "endpoint-key", body)
	requireProblem(t, res, http.StatusNotFound, "borrower.not_found")

	res = fixture.api.as("alice", http.MethodGet, "/operations/"+operation.Id, nil)
	requireProblem(t, res, http.StatusNotFound, "operation.not_found")
}

func TestPublicationRegistrationLendingConditions(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name   string
		status string
	}{
		{name: "paused", status: "paused"},
		{name: "terminating", status: "terminating"},
		{name: "terminated", status: "terminated"},
		{name: "expired", status: "expired"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fixture := newEndpointRegistrationFixture(t)
			alice := appactor.BorrowerReference{UserID: "alice"}

			lease := fixture.store.Data.Lendings[alice]
			if testCase.status == "expired" {
				lease.ExpiresAt = fixture.now
			} else {
				lease.Status = testCase.status
			}

			fixture.store.Data.Lendings[alice] = lease

			res := fixture.post("alice", "alice", "endpoint-key", endpointRequest)
			requireProblem(t, res, http.StatusConflict, "lending.inactive")
		})
	}
}

func TestPublicationRegistrationHeldName(t *testing.T) {
	t.Parallel()

	fixture := newEndpointRegistrationFixture(t)
	alice := appactor.BorrowerReference{UserID: "alice"}
	lease := fixture.store.Data.Lendings[alice]
	lease.Quota.Used = 1
	fixture.claim(t, "kept", lease.ID, domain.Held, time.Time{})

	res := fixture.post("alice", "alice", "endpoint-key", endpointRequest)
	requireProblem(t, res, http.StatusConflict, "lending.quota_exceeded")

	res = fixture.post(
		"alice",
		"alice",
		"endpoint-key",
		`{"publicName":"kept","instanceId":"alice-vm","port":8080}`,
	)
	assertPublicationAcceptance(t, res, lease.ID, "user", "alice")

	claim := fixture.store.Data.Names["kept"]
	if fixture.store.Data.Lendings[alice].Quota.Used != 1 ||
		claim.PublicName().Status() != domain.InUse {
		t.Fatal("reusing a held name must change its state without reserving another slot")
	}
}

func TestPublicationRegistrationNameAndQuotaConflicts(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, code string
		configure  func(*testing.T, *endpointRegistrationFixture)
		status     int
	}{
		{"held by another", "public_name.unavailable", func(t *testing.T, f *endpointRegistrationFixture) {
			t.Helper()

			f.claim(t, "demo", "other", domain.Held, time.Time{})
		}, 409},
		{"in use", "public_name.unavailable", func(t *testing.T, f *endpointRegistrationFixture) {
			t.Helper()

			f.claim(t, "demo", "alice-lease", domain.InUse, time.Time{})
		}, 409},
		{"cooling", "public_name.unavailable", func(t *testing.T, f *endpointRegistrationFixture) {
			t.Helper()

			f.claim(t, "demo", "other", domain.Cooling, f.now.Add(time.Second))
		}, 409},
		{"unknown cooling end", "public_name.unavailable", func(t *testing.T, f *endpointRegistrationFixture) {
			t.Helper()

			f.claim(t, "demo", "other", domain.Cooling, time.Time{})
		}, 409},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fixture := newEndpointRegistrationFixture(t)
			testCase.configure(t, &fixture)
			res := fixture.post("alice", "alice", "endpoint-key", endpointRequest)
			requireProblem(t, res, testCase.status, testCase.code)
		})
	}
}

func TestPublicationRegistrationWithQuotaUnavailable(t *testing.T) {
	t.Parallel()

	fixture := newEndpointRegistrationFixture(t)
	alice := appactor.BorrowerReference{UserID: "alice"}
	lease := fixture.store.Data.Lendings[alice]
	withoutQuota := lease
	withoutQuota.Quota = nil
	fixture.store.Data.Lendings[alice] = withoutQuota

	res := fixture.post("alice", "alice", "endpoint-key", endpointRequest)
	requireProblem(t, res, http.StatusServiceUnavailable, "publication.quota_unavailable")

	saved := &fixture.store.Data
	if len(saved.Names)+len(saved.Endpoints)+len(saved.Operations)+len(saved.Receipts) != 0 {
		t.Fatal("registration with unavailable quota changed storage")
	}

	fixture.store.Data.Lendings[alice] = lease

	res = fixture.post("alice", "alice", "endpoint-key", endpointRequest)
	assertPublicationAcceptance(t, res, lease.ID, "user", "alice")
}

func TestPublicationRegistrationConcurrentAndRollback(t *testing.T) {
	t.Parallel()

	fixture := newEndpointRegistrationFixture(t)
	fixture.store.Data.FailWrite = true
	res := fixture.post("alice", "alice", "endpoint-key", endpointRequest)
	requireProblem(t, res, http.StatusInternalServerError, "internal")

	fixture.store.Data.FailWrite = false
	fixture.store.Conflicts = 1

	results := make(chan response, 2)

	for _, key := range []string{"endpoint-key", "other-key"} {
		go func() { results <- fixture.post("alice", "alice", key, endpointRequest) }()
	}

	first, second := <-results, <-results
	if first.status != http.StatusAccepted {
		first, second = second, first
	}

	operation := assertPublicationAcceptance(t, first, "alice-lease", "user", "alice")
	requireProblem(t, second, http.StatusConflict, "public_name.unavailable")
	checkPublicationReservation(t, &fixture, operation.Target.Id)
}

func TestPublicationRegistrationKeyUsedByAnotherOperation(t *testing.T) {
	t.Parallel()

	fixture := newEndpointRegistrationFixture(t)
	fixture.store.Data.Receipts[[2]string{"alice", "endpoint-key"}] = processmanager.Receipt{
		ActorID: "alice",
		Key:     "endpoint-key",
		Request: processmanager.NewRequestIdentity("compute", "create_instance"),
		Operation: processmanager.OperationView{
			Kind: "create_instance",
		},
	}

	res := fixture.post("alice", "alice", "endpoint-key", endpointRequest)
	requireProblem(t, res, http.StatusUnprocessableEntity, "request.idempotency_mismatch")
}

func TestPublicationRegistrationConcurrentReplay(t *testing.T) {
	t.Parallel()

	fixture := newEndpointRegistrationFixture(t)
	results := make(chan response, 2)

	for range 2 {
		go func() { results <- fixture.post("alice", "alice", "endpoint-key", endpointRequest) }()
	}

	first, replay := <-results, <-results

	operation := assertPublicationAcceptance(t, first, "alice-lease", "user", "alice")
	if replay.status != http.StatusAccepted ||
		replay.header.Get("Location") != first.header.Get("Location") ||
		!bytes.Equal(replay.body, first.body) {
		t.Fatalf("concurrent replay changed the response: %d %s", replay.status, replay.body)
	}

	checkPublicationReservation(t, &fixture, operation.Target.Id)
}
