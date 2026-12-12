package main

import (
	"context"
	"net/http"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

type endpointFixture struct {
	*publicNamesFixture

	endpoints map[domain.EndpointID]app.OwnedEndpoint
}

func (f *endpointFixture) ListEndpoints(
	_ context.Context,
	borrower appactor.BorrowerReference,
) ([]domain.Endpoint, error) {
	var endpoints []domain.Endpoint
	for id := range f.endpoints {
		record := f.endpoints[id]
		if record.Borrower == borrower {
			endpoints = append(endpoints, record.Endpoint)
		}
	}

	return endpoints, nil
}

func (f *endpointFixture) FindEndpoint(
	_ context.Context,
	id domain.EndpointID,
) (app.OwnedEndpoint, error) {
	record, found := f.endpoints[id]
	if !found {
		return app.OwnedEndpoint{}, apperror.NotFound("inventory.not_found")
	}

	return record, nil
}

func endpointClient(t *testing.T, now time.Time) *apiClient {
	t.Helper()

	fixture := &endpointFixture{
		publicNamesFixture: &publicNamesFixture{
			membershipExpires: time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
		},
		endpoints: make(map[domain.EndpointID]app.OwnedEndpoint),
	}
	personal := domain.EndpointSnapshot{
		ID:                "personal",
		PublicName:        "demo",
		InstanceID:        "vm-one",
		Port:              8080,
		DNS:               domain.Ready,
		Route:             domain.Pending,
		TLS:               domain.Failed,
		ObservedAt:        now,
		ActiveOperationID: "operation-one",
	}
	team := domain.EndpointSnapshot{
		ID: "team-service", PublicName: "group", InstanceID: "vm-team", Port: 443,
		DNS: domain.Ready, Route: domain.Ready, TLS: domain.Ready, ObservedAt: now,
	}
	pending := domain.EndpointSnapshot{
		ID: "unobserved", PublicName: "new", InstanceID: "vm-two", Port: 80,
		DNS: domain.Pending, Route: domain.Pending, TLS: domain.Pending,
	}

	fixture.add(t, &personal, appactor.BorrowerReference{UserID: "alice"})
	fixture.add(t, &team, appactor.BorrowerReference{OrganizationID: "team"})
	fixture.add(t, &pending, appactor.BorrowerReference{UserID: "alice"})

	queries := app.NewQueries(nil, fixture, fixture, appclock.Func(func() time.Time { return now }))

	return newPublicationClient(t, fixture, queries)
}

func (f *endpointFixture) add(
	t *testing.T,
	state *domain.EndpointSnapshot,
	owner appactor.BorrowerReference,
) {
	t.Helper()

	endpoint, err := domain.RestoreEndpoint(state)
	if err != nil {
		t.Fatal(err)
	}

	f.endpoints[state.ID] = app.OwnedEndpoint{Endpoint: endpoint, Borrower: owner}
}

func TestEndpointLists(t *testing.T) {
	t.Parallel()

	api := endpointClient(t, time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	for _, testCase := range []struct {
		name            string
		actor, borrower string
		count           int
	}{
		{"personal", "alice", "alice", 2},
		{"organization", "alice", "team", 1},
		{"empty borrower", "empty", "empty", 0},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := api.as(
				testCase.actor,
				http.MethodGet,
				"/borrowers/"+testCase.borrower+"/endpoints",
				nil,
			)
			if res.status != http.StatusOK {
				t.Fatalf("status %d: %s", res.status, res.body)
			}

			var list openapi.EndpointList

			res.json(t, &list)

			if list.Items == nil || len(list.Items) != testCase.count {
				t.Fatalf("wrong inventory for %s: %s", testCase.borrower, res.body)
			}

			if testCase.borrower == "team" && list.Items[0].Id != "team-service" {
				t.Fatalf("wrong team inventory: %s", res.body)
			}
		})
	}
}

func TestEndpointDetailStates(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	api := endpointClient(t, now)
	for _, testCase := range []struct {
		name            string
		id              string
		dns, route, tls openapi.EndpointPartState
	}{
		{
			"personal endpoint", "personal", openapi.EndpointPartStateReady,
			openapi.EndpointPartStatePending, openapi.EndpointPartStateFailed,
		},
		{
			"organization endpoint", "team-service", openapi.EndpointPartStateReady,
			openapi.EndpointPartStateReady, openapi.EndpointPartStateReady,
		},
		{
			"unobserved endpoint", "unobserved", openapi.EndpointPartStatePending,
			openapi.EndpointPartStatePending, openapi.EndpointPartStatePending,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := api.as("alice", http.MethodGet, "/endpoints/"+testCase.id, nil)
			if res.status != http.StatusOK {
				t.Fatalf("status %d: %s", res.status, res.body)
			}

			var detail openapi.Endpoint

			res.json(t, &detail)

			if detail.Id != testCase.id || detail.Dns != testCase.dns ||
				detail.Route != testCase.route ||
				detail.Tls != testCase.tls {
				t.Fatalf("wrong endpoint state: %s", res.body)
			}

			assertEndpointMetadata(t, res, &detail, now)
		})
	}
}

func assertEndpointMetadata(t *testing.T, res response, detail *openapi.Endpoint, now time.Time) {
	t.Helper()

	if detail.Id == "unobserved" {
		var fields map[string]any
		res.json(t, &fields)

		observation, present := fields["observedAt"]

		_, activeOperationPresent := fields["activeOperationId"]
		if !present || observation != nil || activeOperationPresent {
			t.Fatalf("expected null observation and omitted optional operation: %s", res.body)
		}

		return
	}

	if detail.ObservedAt == nil || !detail.ObservedAt.Equal(now) {
		t.Fatalf("wrong observation timestamp: %s", res.body)
	}

	if detail.Id == "personal" &&
		(detail.PublicName != "demo" || detail.InstanceId != "vm-one" || detail.Port != 8080 ||
			detail.ActiveOperationId == nil || *detail.ActiveOperationId != "operation-one") {
		t.Fatalf("wrong configuration or active operation: %s", res.body)
	}
}

func TestEndpointAccess(t *testing.T) {
	t.Parallel()

	api := endpointClient(t, time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC))
	for _, path := range []string{"/borrowers/alice/endpoints", "/endpoints/personal"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			res := api.raw(http.MethodGet, "/api/v1"+path, nil, nil)
			requireProblem(t, res, http.StatusUnauthorized, "auth.unauthenticated")
		})
	}

	for _, testCase := range []struct {
		name     string
		borrower string
	}{
		{name: "organization", borrower: "team"},
		{name: "empty", borrower: "empty"},
		{name: "unknown", borrower: "absent"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := api.as(
				"alice",
				http.MethodGet,
				"/borrowers/"+testCase.borrower+"/endpoints",
				nil,
			)
			requireProblem(t, res, http.StatusNotFound, "borrower.not_found")
		})
	}

	for _, testCase := range []struct{ name, actor, id string }{
		{"organization endpoint", "alice", "team-service"},
		{"empty user's endpoint", "empty", "personal"},
		{"missing endpoint", "alice", "missing"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := api.as(testCase.actor, http.MethodGet, "/endpoints/"+testCase.id, nil)
			requireProblem(t, res, http.StatusNotFound, "endpoint.not_found")
		})
	}
}

func TestEndpointHiddenWhenUserIDMatchesOrganizationID(t *testing.T) {
	t.Parallel()

	const alice = "alice"

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	fixture := &endpointFixture{
		publicNamesFixture: &publicNamesFixture{},
		endpoints:          make(map[domain.EndpointID]app.OwnedEndpoint),
	}
	state := domain.EndpointSnapshot{
		ID: "organization-service", PublicName: "shared", InstanceID: "vm-alice", Port: 443,
		DNS: domain.Ready, Route: domain.Ready, TLS: domain.Ready, ObservedAt: now,
	}
	fixture.add(t, &state, appactor.BorrowerReference{OrganizationID: alice})

	// The caller can act as the individual alice and has no organization membership.
	borrower, err := fixture.ActingBorrower(t.Context(), alice, alice, now)
	if err != nil || borrower != (appactor.BorrowerReference{UserID: alice}) {
		t.Fatalf("expected the personal borrower reference, got %+v: %v", borrower, err)
	}

	queries := app.NewQueries(nil, fixture, fixture, appclock.Func(func() time.Time { return now }))
	api := newPublicationClient(t, fixture, queries)
	res := api.as(alice, http.MethodGet, "/endpoints/"+string(state.ID), nil)
	requireProblem(t, res, http.StatusNotFound, "endpoint.not_found")
}
