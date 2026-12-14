package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/publication"
)

var errPublishedInventory = errors.New(privateSourceMessage)

type publishedInventory struct {
	byLending map[string][]domain.Endpoint
	err       error
	reads     atomic.Int32
}

func (f *publishedInventory) ListLendingEndpoints(
	_ context.Context,
	lendingID string,
) ([]domain.Endpoint, error) {
	f.reads.Add(1)

	if f.err != nil {
		return nil, f.err
	}

	items, exists := f.byLending[lendingID]
	if !exists {
		return nil, apperror.NotFound("inventory.lending_missing")
	}

	return items, nil
}

type publicationProfiles map[string]identity.MeView

func (p publicationProfiles) IsLender(_ context.Context, caller actor.Principal) (bool, error) {
	profile := p[caller.UserID]

	return identity.ProfileIsLender(&profile, caller)
}

func adminLendingEndpointsClient(t *testing.T, reader app.LendingEndpointReader) *apiClient {
	t.Helper()

	profiles := publicationProfiles{
		"owner": {ID: "owner", Role: "owner"},
		"alice": {ID: "alice", Role: "borrower", Borrowers: []identity.BorrowerView{
			{ID: "alice", Kind: actor.BorrowerKindUser},
		}},
		"bob": {ID: "bob", Role: "borrower"},
		"org-admin": {ID: "org-admin", Role: "borrower", Borrowers: []identity.BorrowerView{
			{ID: "team", Kind: actor.BorrowerKindOrganization, OrganizationAdmin: true},
		}},
	}
	queries := app.NewAdminEndpointQueries(reader, profiles, fixedClock{}, nil)
	server := httpapi.NewServer(httpapi.Handlers{AdminEndpoints: pres.NewAdminHandler(queries)})

	return newTestAPI(t, withAPI(server, actionSessions{}))
}

func adminEndpointPath(lendingID string) string {
	return "/admin/lendings/" + lendingID + "/endpoints"
}

func savedEndpoint(t *testing.T, state *domain.EndpointSnapshot) domain.Endpoint {
	t.Helper()

	endpoint, err := domain.RestoreEndpoint(state)
	if err != nil {
		t.Fatal(err)
	}

	return endpoint
}

func TestAdminLendingEndpointsList(t *testing.T) {
	t.Parallel()

	now := fixedClock{}.Now()
	partial := savedEndpoint(t, &domain.EndpointSnapshot{
		ID: "partial", PublicName: "demo", InstanceID: "vm-one", Port: 8080,
		DNS: domain.Ready, Route: domain.Pending, TLS: domain.Failed,
		ObservedAt: now, ActiveOperationID: "publish-op",
	})
	unobserved := savedEndpoint(t, &domain.EndpointSnapshot{
		ID: "new", PublicName: "new", InstanceID: "vm-two", Port: 80,
		DNS: domain.Pending, Route: domain.Pending, TLS: domain.Pending,
	})
	old := savedEndpoint(t, &domain.EndpointSnapshot{
		ID: "old", PublicName: "old", InstanceID: "vm-old", Port: 443,
		DNS: domain.Ready, Route: domain.Ready, TLS: domain.Ready, ObservedAt: now,
	})
	other := savedEndpoint(t, &domain.EndpointSnapshot{
		ID: "other", PublicName: "other", InstanceID: "vm-team", Port: 443,
		DNS: domain.Ready, Route: domain.Ready, TLS: domain.Ready, ObservedAt: now,
	})
	api := adminLendingEndpointsClient(
		t,
		&publishedInventory{byLending: map[string][]domain.Endpoint{
			"alice-current": {
				partial,
				unobserved,
			},
			"alice-previous": {old},
			"team":           {other},
			"empty":          nil,
		}},
	)

	res := api.as("owner", http.MethodGet, adminEndpointPath("alice-current"), nil)
	if res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}

	assertAdminEndpointList(t, res, now)

	empty := api.as("owner", http.MethodGet, adminEndpointPath("empty"), nil)
	if empty.status != http.StatusOK || strings.TrimSpace(string(empty.body)) != `{"items":[]}` {
		t.Fatalf("empty lending status %d: %s", empty.status, empty.body)
	}
}

func assertAdminEndpointList(t *testing.T, res response, now time.Time) {
	t.Helper()

	var list openapi.EndpointList
	res.json(t, &list)

	if len(list.Items) != 2 || list.Items[0].Id != "partial" || list.Items[1].Id != "new" {
		t.Fatalf("unexpected endpoints: %s", res.body)
	}

	partial, unobserved := &list.Items[0], &list.Items[1]
	if partial.PublicName != "demo" || partial.InstanceId != "vm-one" || partial.Port != 8080 ||
		partial.Dns != openapi.EndpointPartStateReady || partial.Route != openapi.EndpointPartStatePending ||
		partial.Tls != openapi.EndpointPartStateFailed || partial.ObservedAt == nil || !partial.ObservedAt.Equal(now) ||
		partial.ActiveOperationId == nil || *partial.ActiveOperationId != "publish-op" ||
		unobserved.Dns != openapi.EndpointPartStatePending || unobserved.Route != openapi.EndpointPartStatePending ||
		unobserved.Tls != openapi.EndpointPartStatePending {
		t.Fatalf("wrong configuration or observation: %s", res.body)
	}

	var raw struct {
		Items []map[string]any `json:"items"`
	}
	res.json(t, &raw)

	observation, observationPresent := raw.Items[1]["observedAt"]
	if !observationPresent || observation != nil {
		t.Fatalf("expected null observation: %s", res.body)
	}

	_, operationPresent := raw.Items[1]["activeOperationId"]
	if operationPresent {
		t.Fatalf("expected omitted optional operation: %s", res.body)
	}
}

func TestAdminLendingEndpointsAuthorization(t *testing.T) {
	t.Parallel()

	reader := &publishedInventory{
		byLending: map[string][]domain.Endpoint{"alice-current": nil, "team": nil},
	}
	api := adminLendingEndpointsClient(t, reader)

	unauthenticated := api.raw(
		http.MethodGet,
		"/api/v1"+adminEndpointPath("alice-current"),
		nil,
		nil,
	)
	requireProblem(t, unauthenticated, http.StatusUnauthorized, "auth.unauthenticated")

	for _, testCase := range []struct{ user, existingLending string }{
		{user: "bob", existingLending: "alice-current"},
		{user: "alice", existingLending: "alice-current"},
		{user: "org-admin", existingLending: "team"},
	} {
		for _, lendingID := range []string{testCase.existingLending, "missing"} {
			res := api.as(testCase.user, http.MethodGet, adminEndpointPath(lendingID), nil)
			requireProblem(t, res, http.StatusForbidden, "auth.owner_required")
		}
	}

	if reads := reader.reads.Load(); reads != 0 {
		t.Fatalf("unauthorized requests read the inventory %d times", reads)
	}

	missing := api.as("owner", http.MethodGet, adminEndpointPath("missing"), nil)
	requireProblem(t, missing, http.StatusNotFound, "lending.not_found")
}

func TestAdminLendingEndpointsReaderFailure(t *testing.T) {
	t.Parallel()

	failed := adminLendingEndpointsClient(
		t,
		&publishedInventory{err: errPublishedInventory},
	)
	res := failed.as("owner", http.MethodGet, adminEndpointPath("alice-current"), nil)
	requireProblem(t, res, http.StatusInternalServerError, "internal")

	if strings.Contains(string(res.body), privateSourceMessage) {
		t.Fatalf("reader error leaked into response: %s", res.body)
	}

	unconnected := adminLendingEndpointsClient(t, app.UnavailableLendingEndpoints{})
	res = unconnected.as("owner", http.MethodGet, adminEndpointPath("alice-current"), nil)
	requireProblem(t, res, http.StatusNotImplemented, "api.not_implemented")
}
