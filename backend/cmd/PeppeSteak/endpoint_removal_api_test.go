package main

import (
	"bytes"
	"net/http"
	"testing"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const removalKey = "endpoint-removal"

func (f *endpointRegistrationFixture) remove(actor, endpointID, key string) response {
	headers := map[string]string{
		"Origin":          testOrigin,
		"Sec-Fetch-Site":  "same-origin",
		"Idempotency-Key": key,
	}
	if actor != "" {
		headers["Cookie"] = httpapi.SessionCookieName + "=" + actor
	}

	return f.api.raw(http.MethodDelete, "/api/v1/endpoints/"+endpointID, nil, headers)
}

func (f *endpointRegistrationFixture) confirmRegistration(
	t *testing.T,
	id domain.EndpointID,
) {
	t.Helper()

	record := f.store.data.endpoints[id]
	snapshot := record.Endpoint.Snapshot()
	snapshot.ActiveOperationID = ""
	snapshot.DNS, snapshot.Route, snapshot.TLS = domain.Ready, domain.Ready, domain.Ready
	snapshot.ObservedAt = f.now

	endpoint, err := domain.RestoreEndpoint(&snapshot)
	if err != nil {
		t.Fatal(err)
	}

	record.Endpoint = endpoint
	f.store.data.endpoints[id] = record
}

func registeredEndpoint(t *testing.T, fixture *endpointRegistrationFixture) domain.EndpointID {
	t.Helper()

	res := fixture.post("alice", "alice", "endpoint-registration", endpointRequest)
	operation := assertPublicationAcceptance(t, res, "alice-lease", "user", "alice")

	return domain.EndpointID(operation.Target.Id)
}

func assertRemovalAcceptance(t *testing.T, res response, endpointID string) openapi.Operation {
	t.Helper()

	if res.status != http.StatusAccepted {
		t.Fatalf("expected 202, got %d %s", res.status, res.body)
	}

	var operation openapi.Operation

	res.json(t, &operation)

	if operation.Kind != "delete_endpoint" || operation.Status != "pending" ||
		operation.Target.Type != "endpoint" || operation.Target.Id != endpointID ||
		res.header.Get("Location") != "/api/v1/operations/"+operation.Id {
		t.Fatalf("unexpected removal response: %s", res.body)
	}

	expected := []openapi.OperationStepName{"remove_route", "delete_dns_record", "revoke_port"}

	if len(operation.Steps) != len(expected) {
		t.Fatalf("unexpected steps: %+v", operation.Steps)
	}

	for i, step := range operation.Steps {
		if step.Name != expected[i] || step.Status != "pending" {
			t.Fatalf("unexpected step %d: %+v", i, step)
		}
	}

	return operation
}

func TestPublicationRemovalAcceptance(t *testing.T) {
	t.Parallel()

	fixture := newEndpointRegistrationFixture(t)
	id := registeredEndpoint(t, &fixture)
	fixture.confirmRegistration(t, id)

	alice := appactor.BorrowerReference{UserID: "alice"}
	lease := fixture.store.data.lendings[alice]
	lease.Quota.Limit = 2
	other := fixture.post(
		"alice",
		"alice",
		"other-registration",
		`{"publicName":"another","instanceId":"alice-vm","port":8080}`,
	)
	otherOp := assertPublicationAcceptance(t, other, "alice-lease", "user", "alice")
	otherID := domain.EndpointID(otherOp.Target.Id)
	otherEndpoint := fixture.store.data.endpoints[otherID]
	record := fixture.store.data.endpoints[id]
	observation := record.Endpoint.Snapshot()
	instance := fixture.store.data.instances[observation.InstanceID]

	res := fixture.remove("alice", string(id), removalKey)

	operation := assertRemovalAcceptance(t, res, string(id))
	if operation.Borrower.Id != "alice" || operation.LendingId != "alice-lease" {
		t.Fatalf("unexpected removal scope: %s", res.body)
	}

	record = fixture.store.data.endpoints[id]
	observation.ActiveOperationID = operation.Id

	claim := fixture.store.data.names[observation.PublicName]
	if record.Endpoint.Snapshot() != observation || claim.PublicName().Status() != domain.InUse ||
		fixture.store.data.lendings[alice].Quota.Used != 2 ||
		fixture.store.data.instances[observation.InstanceID] != instance ||
		fixture.store.data.endpoints[otherID] != otherEndpoint {
		t.Fatal("acceptance changed observations, the name, quota, VM or another endpoint")
	}

	poll := fixture.api.as("alice", http.MethodGet, "/operations/"+operation.Id, nil)
	if poll.status != http.StatusOK || !bytes.Equal(res.body, poll.body) {
		t.Fatalf("unexpected poll response: %d %s", poll.status, poll.body)
	}

	replay := fixture.remove("alice", string(id), removalKey)
	requireSameRemovalResponse(t, res, replay)
	requireProblem(
		t,
		fixture.remove("alice", string(otherID), removalKey),
		422,
		"request.idempotency_mismatch",
	)
	requireProblem(
		t,
		fixture.remove("alice", string(id), "other-removal"),
		409,
		"endpoint.state_conflict",
	)
	requireProblem(
		t,
		fixture.remove("alice", string(id), "endpoint-registration"),
		422,
		"request.idempotency_mismatch",
	)

	// Simulate confirmed external removal to check the handoff and replay contract.
	err := claim.HoldAfterRemoval(record.LendingID)
	if err != nil {
		t.Fatal(err)
	}

	fixture.store.data.names[observation.PublicName] = claim
	delete(fixture.store.data.endpoints, id)
	requireSameRemovalResponse(t, res, fixture.remove("alice", string(id), removalKey))
	requireProblem(
		t,
		fixture.remove("alice", string(id), "other-removal"),
		404,
		"endpoint.not_found",
	)
	requireProblem(t, fixture.post("alice", "alice", "new-registration",
		`{"publicName":"new","instanceId":"alice-vm","port":8080}`), 409, "lending.quota_exceeded")

	reuse := fixture.post("alice", "alice", "reuse-held-name", endpointRequest)
	assertPublicationAcceptance(t, reuse, "alice-lease", "user", "alice")

	if fixture.store.data.lendings[alice].Quota.Used != 2 {
		t.Fatal("reusing a held name reserved an extra slot")
	}
}

func requireSameRemovalResponse(t *testing.T, first, replay response) {
	t.Helper()

	if replay.status != first.status ||
		replay.header.Get("Location") != first.header.Get("Location") ||
		!bytes.Equal(replay.body, first.body) {
		t.Fatalf("replay changed the response: %d %s", replay.status, replay.body)
	}
}

func TestPublicationRemovalAuthorization(t *testing.T) {
	t.Parallel()

	fixture := newEndpointRegistrationFixture(t)
	id := registeredEndpoint(t, &fixture)
	requireProblem(t, fixture.remove("", string(id), removalKey), 401, "auth.unauthenticated")
	requireProblem(t, fixture.remove("bob", string(id), removalKey), 404, "endpoint.not_found")
	requireProblem(t, fixture.remove("owner", string(id), removalKey), 404, "endpoint.not_found")
	requireProblem(t, fixture.remove("alice", "absent", removalKey), 404, "endpoint.not_found")
	requireProblem(
		t,
		fixture.remove("alice", string(id), "short"),
		422,
		"request.invalid_idempotency_key",
	)
	requireProblem(
		t,
		fixture.remove("alice", string(id), removalKey),
		409,
		"endpoint.state_conflict",
	)

	// The string "alice" resolves to the user, so it cannot authorize an organization of that name.
	record := fixture.store.data.endpoints[id]
	record.Borrower = appactor.BorrowerReference{OrganizationID: "alice"}
	fixture.store.data.endpoints[id] = record
	requireProblem(t, fixture.remove("alice", string(id), removalKey), 404, "endpoint.not_found")
}

func TestPublicationRemovalOrganization(t *testing.T) {
	t.Parallel()

	fixture := newEndpointRegistrationFixture(t)
	res := fixture.post(
		"alice",
		"team",
		"team-registration",
		`{"publicName":"demo","instanceId":"team-vm","port":443}`,
	)
	created := assertPublicationAcceptance(t, res, "team-lease", "organization", "team")
	fixture.confirmRegistration(t, domain.EndpointID(created.Target.Id))

	res = fixture.remove("alice", created.Target.Id, removalKey)

	operation := assertRemovalAcceptance(t, res, created.Target.Id)
	if operation.Borrower.Kind != "organization" || operation.Borrower.Id != "team" {
		t.Fatalf("expected the stored organization owner: %s", res.body)
	}

	fixture.access.memberUntil = fixture.now
	requireProblem(
		t,
		fixture.remove("alice", created.Target.Id, removalKey),
		404,
		"endpoint.not_found",
	)
	requireProblem(
		t,
		fixture.remove("alice", created.Target.Id, "other-removal"),
		404,
		"endpoint.not_found",
	)
}

func TestPublicationRemovalLendingConditions(t *testing.T) {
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
			id := registeredEndpoint(t, &fixture)
			fixture.confirmRegistration(t, id)

			alice := appactor.BorrowerReference{UserID: "alice"}

			lease := fixture.store.data.lendings[alice]
			if testCase.status == "expired" {
				lease.ExpiresAt = fixture.now
			} else {
				lease.Status = testCase.status
			}

			fixture.store.data.lendings[alice] = lease
			requireProblem(
				t,
				fixture.remove("alice", string(id), removalKey),
				409,
				"lending.inactive",
			)
		})
	}
}

func TestPublicationRemovalConcurrencyAndRollback(t *testing.T) {
	t.Parallel()

	for _, key := range []string{removalKey, "other-removal"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()

			fixture := newEndpointRegistrationFixture(t)
			id := registeredEndpoint(t, &fixture)
			fixture.confirmRegistration(t, id)

			fixture.store.data.failWrite = true
			requireProblem(t, fixture.remove("alice", string(id), removalKey), 500, "internal")

			fixture.store.data.failWrite = false
			fixture.store.conflicts = 1
			results := make(chan response, 2)

			for _, concurrentKey := range []string{removalKey, key} {
				go func() { results <- fixture.remove("alice", string(id), concurrentKey) }()
			}

			first, second := <-results, <-results
			if first.status != http.StatusAccepted {
				first, second = second, first
			}

			assertRemovalAcceptance(t, first, string(id))

			if key == removalKey {
				requireSameRemovalResponse(t, first, second)
			} else {
				requireProblem(t, second, 409, "endpoint.state_conflict")
			}

			if len(fixture.store.data.operations) != 2 || len(fixture.store.data.receipts) != 2 {
				t.Fatal("expected one registration and one removal")
			}
		})
	}
}
