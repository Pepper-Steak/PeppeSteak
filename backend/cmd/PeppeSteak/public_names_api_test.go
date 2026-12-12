package main

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
	prescompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/publication"
)

type publicNamesFixture struct {
	inventory         map[appactor.BorrowerReference][]domain.PublicName
	membershipExpires time.Time
}

var errUnexpectedPublicNameRead = errors.New("unexpected public name inventory read")

func (f *publicNamesFixture) ListPublicNames(
	_ context.Context,
	borrower appactor.BorrowerReference,
) ([]domain.PublicName, error) {
	names, found := f.inventory[borrower]
	if !found {
		return nil, errUnexpectedPublicNameRead
	}

	return names, nil
}

func (f *publicNamesFixture) ActingBorrower(
	_ context.Context,
	userID, borrowerID string,
	now time.Time,
) (appactor.BorrowerReference, error) {
	if (userID == "alice" || userID == "empty") && userID == borrowerID {
		return appactor.BorrowerReference{UserID: userID}, nil
	}

	if userID == "alice" && borrowerID == "team" && now.Before(f.membershipExpires) {
		return appactor.BorrowerReference{OrganizationID: borrowerID}, nil
	}

	return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
}

func (*publicNamesFixture) Authenticate(
	_ context.Context,
	token string,
) (appactor.Principal, error) {
	return appactor.Principal{UserID: token, Role: "borrower"}, nil
}

func newPublicNamesClient(t *testing.T, now time.Time) *apiClient {
	t.Helper()

	fixture := &publicNamesFixture{
		inventory: map[appactor.BorrowerReference][]domain.PublicName{
			{UserID: "alice"}: {
				testPublicName(t, "personal", domain.InUse),
				testPublicName(t, "cooling", domain.Cooling),
			},
			{OrganizationID: "team"}: {testPublicName(t, "shared", domain.Held)},
			{UserID: "empty"}:        nil,
		},
		membershipExpires: time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
	}

	queries := app.NewQueries(fixture, nil, fixture, appclock.Func(func() time.Time { return now }))

	return newPublicationClient(t, fixture, queries)
}

func newPublicationClient(
	t *testing.T,
	authenticator identity.SessionAuthenticator,
	queries *app.Queries,
) *apiClient {
	t.Helper()

	server := httpapi.NewServer(
		httpapi.Handlers{Instances: prescompute.Handler{}, Publication: pres.NewHandler(queries)},
	)

	return newTestAPI(t, withAPI(server, authenticator))
}

func testPublicName(t *testing.T, label string, status domain.PublicNameStatus) domain.PublicName {
	t.Helper()

	name, err := domain.RestorePublicName(label, status)
	if err != nil {
		t.Fatal(err)
	}

	return name
}

func TestPublicNamesList(t *testing.T) {
	t.Parallel()

	api := newPublicNamesClient(t, time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	for _, testCase := range []struct {
		name           string
		user, borrower string
		want           []openapi.PublicName
	}{
		{"personal names", "alice", "alice", []openapi.PublicName{{Name: "personal", Status: openapi.InUse}}},
		{"organization names", "alice", "team", []openapi.PublicName{{Name: "shared", Status: openapi.Held}}},
		{"empty list", "empty", "empty", nil},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := api.as(
				testCase.user,
				http.MethodGet,
				"/borrowers/"+testCase.borrower+"/public-names",
				nil,
			)
			if res.status != http.StatusOK {
				t.Fatalf("status %d: %s", res.status, res.body)
			}

			var list openapi.PublicNameList

			res.json(t, &list)

			if list.Items == nil || !slices.Equal(list.Items, testCase.want) {
				t.Fatalf("unexpected list: %s", res.body)
			}
		})
	}
}

func TestPublicNamesAccess(t *testing.T) {
	t.Parallel()

	api := newPublicNamesClient(t, time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC))
	requireProblem(
		t,
		api.raw(http.MethodGet, "/api/v1/borrowers/alice/public-names", nil, nil),
		http.StatusUnauthorized,
		"auth.unauthenticated",
	)

	for _, testCase := range []struct {
		name     string
		borrower string
	}{
		{name: "organization", borrower: "team"},
		{name: "empty borrower", borrower: "empty"},
		{name: "unknown borrower", borrower: "absent"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := api.as(
				"alice",
				http.MethodGet,
				"/borrowers/"+testCase.borrower+"/public-names",
				nil,
			)
			requireProblem(t, res, http.StatusNotFound, "borrower.not_found")
		})
	}
}
