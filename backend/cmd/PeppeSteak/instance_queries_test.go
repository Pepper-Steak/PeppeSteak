package main

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

type queryFixture struct {
	instances         []app.InstanceView
	connections       map[string]domain.ConnectionDetails
	membershipExpires time.Time
}

func (f *queryFixture) ListInstances(
	_ context.Context,
	borrower appactor.BorrowerReference,
) ([]app.InstanceView, error) {
	var items []app.InstanceView

	for index := range f.instances {
		if f.instances[index].Borrower == borrower {
			items = append(items, f.instances[index])
		}
	}

	return items, nil
}

func (f *queryFixture) FindInstance(_ context.Context, id string) (app.InstanceView, error) {
	for index := range f.instances {
		if f.instances[index].ID == id {
			return f.instances[index], nil
		}
	}

	return app.InstanceView{}, apperror.NotFound("inventory.missing")
}

var errUnexpectedConnectionRead = errors.New("connection read without a fixture")

func (f *queryFixture) ReadConnection(
	_ context.Context,
	id string,
) (domain.ConnectionDetails, error) {
	details, found := f.connections[id]
	if !found {
		return domain.ConnectionDetails{}, errUnexpectedConnectionRead
	}

	return details, nil
}

func (f *queryFixture) ActingBorrower(
	_ context.Context,
	userID, borrowerID string,
	now time.Time,
) (appactor.BorrowerReference, error) {
	if userID == borrowerID {
		return appactor.BorrowerReference{UserID: userID}, nil
	}

	if borrowerID == "team" && userID == "alice" && now.Before(f.membershipExpires) {
		return appactor.BorrowerReference{OrganizationID: borrowerID}, nil
	}

	return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
}

func (*queryFixture) Authenticate(
	_ context.Context,
	token string,
) (appidentity.AuthenticatedSession, error) {
	return tokenSession(token), nil
}

func instanceQueryClient(t *testing.T, now time.Time) *apiClient {
	t.Helper()

	details := domain.ConnectionDetails{
		BastionHost:         "jump.example.test",
		BastionUser:         "borrower",
		BastionPort:         22,
		BastionFingerprint:  "SHA256:bastion",
		InstanceAddress:     "192.0.2.10",
		InstanceUser:        "linux",
		InstanceFingerprint: "SHA256:instance",
	}
	unknown := details
	unknown.InstanceFingerprint = ""
	fixture := &queryFixture{
		instances: []app.InstanceView{
			{
				ID:                "personal",
				Borrower:          appactor.BorrowerReference{UserID: "alice"},
				Lifecycle:         "creating",
				DesiredState:      "running",
				ObservedState:     "unknown",
				ActiveOperationID: "op-create",
			},
			{
				ID:            "team-vm",
				Borrower:      appactor.BorrowerReference{OrganizationID: "team"},
				Lifecycle:     "ready",
				DesiredState:  "running",
				ObservedState: "stopped",
				ObservedAt:    now,
				IPAddress:     details.InstanceAddress,
			},
			{
				ID:            "pending-key",
				Borrower:      appactor.BorrowerReference{OrganizationID: "team"},
				Lifecycle:     "awaiting_first_boot",
				DesiredState:  "running",
				ObservedState: "running",
			},
			{ID: "other", Borrower: appactor.BorrowerReference{UserID: "bob"}},
		},
		connections: map[string]domain.ConnectionDetails{
			"personal":    {},
			"team-vm":     details,
			"pending-key": unknown,
		},
		membershipExpires: time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
	}
	queries := app.NewInstanceQueries(
		fixture,
		fixture,
		appclock.Func(func() time.Time { return now }),
	)
	server := httpapi.NewServer(
		httpapi.Handlers{Instances: pres.Handler{}, VMQueries: pres.NewQueryHandler(queries)},
	)

	return newTestAPI(t, withAPI(server, fixture))
}

func TestInstanceQueryViews(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	api := instanceQueryClient(t, now)

	for _, testCase := range []struct {
		name                     string
		actor, borrower, firstID string
		count                    int
	}{
		{"personal", "alice", "alice", "personal", 1},
		{"organization", "alice", "team", "team-vm", 2},
		{"empty borrower", "empty", "empty", "", 0},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := api.as(
				testCase.actor,
				http.MethodGet,
				"/borrowers/"+testCase.borrower+"/instances",
				nil,
			)
			requireStatus(t, res, http.StatusOK)

			var list openapi.InstanceList
			res.json(t, &list)

			if list.Items == nil || len(list.Items) != testCase.count {
				t.Fatalf("unexpected list: %s", res.body)
			}

			if testCase.count > 0 && list.Items[0].Id != testCase.firstID {
				t.Fatalf("unexpected borrower inventory: %s", res.body)
			}
		})
	}

	res := api.as("alice", http.MethodGet, "/instances/team-vm", nil)
	requireStatus(t, res, http.StatusOK)

	var instance openapi.Instance

	res.json(t, &instance)

	if instance.Lifecycle != "ready" || instance.DesiredState != "running" ||
		instance.ObservedState != "stopped" {
		t.Fatalf("wrong VM state: %s", res.body)
	}

	if instance.ObservedAt == nil || !instance.ObservedAt.Equal(now) ||
		instance.Borrower.Kind != openapi.BorrowerKindOrganization {
		t.Fatalf("wrong observation time or borrower: %s", res.body)
	}
}

func TestInstanceConnectionViews(t *testing.T) {
	t.Parallel()

	api := instanceQueryClient(t, time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))

	for _, testCase := range []struct {
		name        string
		id          string
		status      openapi.ConnectionStatus
		fingerprint string
	}{
		{"personal instance", "personal", openapi.ConnectionStatusPreparing, ""},
		{"organization instance", "team-vm", openapi.ConnectionStatusReady, "SHA256:instance"},
		{"missing key", "pending-key", openapi.ConnectionStatusHostKeyUnknown, ""},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := api.as("alice", http.MethodGet, "/instances/"+testCase.id+"/connection", nil)
			requireStatus(t, res, http.StatusOK)

			var snapshot openapi.Connection

			res.json(t, &snapshot)

			if snapshot.Status != testCase.status ||
				valueOf(snapshot.InstanceHostKeyFingerprint) != testCase.fingerprint {
				t.Fatalf("unexpected connection: %s", res.body)
			}

			if testCase.id == "pending-key" && snapshot.InstanceHostKeyFingerprint != nil {
				t.Fatalf("missing fingerprint must be null: %s", res.body)
			}
		})
	}
}

func TestInstanceQueryAccess(t *testing.T) {
	t.Parallel()

	api := instanceQueryClient(t, time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC))
	requireProblem(
		t,
		api.as("alice", http.MethodGet, "/borrowers/team/instances", nil),
		404,
		"borrower.not_found",
	)
	requireProblem(
		t,
		api.as("alice", http.MethodGet, "/borrowers/absent/instances", nil),
		404,
		"borrower.not_found",
	)

	for _, testCase := range []struct {
		name   string
		id     string
		suffix string
	}{
		{name: "other borrower's instance", id: "other"},
		{name: "organization instance", id: "team-vm"},
		{name: "missing instance", id: "absent"},
		{name: "other borrower's connection", id: "other", suffix: "/connection"},
		{name: "organization connection", id: "team-vm", suffix: "/connection"},
		{name: "missing connection", id: "absent", suffix: "/connection"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			requireProblem(
				t,
				api.as("alice", http.MethodGet, "/instances/"+testCase.id+testCase.suffix, nil),
				404,
				"instance.not_found",
			)
		})
	}
}

func requireStatus(t *testing.T, res response, want int) {
	t.Helper()

	if res.status != want {
		t.Fatalf("status %d, want %d: %s", res.status, want, res.body)
	}
}

func valueOf(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
