package publication_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

type accessFixture struct {
	borrower appactor.BorrowerReference
	err      error
}

var errIdentityUnavailable = errors.New("identity unavailable")

func (f accessFixture) ActingBorrower(
	context.Context,
	string,
	string,
	time.Time,
) (appactor.BorrowerReference, error) {
	return f.borrower, f.err
}

type inventoryFixture struct{ reads int }

func (f *inventoryFixture) ListPublicNames(
	context.Context,
	appactor.BorrowerReference,
) ([]domain.PublicName, error) {
	f.reads++

	return nil, nil
}

func (f *inventoryFixture) ListEndpoints(
	context.Context,
	appactor.BorrowerReference,
) ([]domain.Endpoint, error) {
	f.reads++

	return nil, nil
}

func (*inventoryFixture) FindEndpoint(
	context.Context,
	domain.EndpointID,
) (app.OwnedEndpoint, error) {
	return app.OwnedEndpoint{}, apperror.NotFound("endpoint.not_found")
}

func TestListsRejectInvalidBorrowerReferences(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name     string
		borrower appactor.BorrowerReference
	}{
		{name: "empty", borrower: appactor.BorrowerReference{}},
		{name: "other user", borrower: appactor.BorrowerReference{UserID: "other"}},
		{name: "other organization", borrower: appactor.BorrowerReference{OrganizationID: "other"}},
		{name: "both ids match", borrower: appactor.BorrowerReference{UserID: "alice", OrganizationID: "alice"}},
		{name: "user does not match", borrower: appactor.BorrowerReference{UserID: "other", OrganizationID: "alice"}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			borrower := testCase.borrower
			inventory := &inventoryFixture{}
			queries := app.NewQueries(
				inventory,
				inventory,
				accessFixture{borrower: borrower},
				clock.Func(time.Now),
			)
			ctx := appactor.WithPrincipal(t.Context(), appactor.Principal{UserID: "alice"})
			caller := appactor.Principal{UserID: "alice"}
			_, namesErr := queries.ListPublicNames(ctx, caller, "alice")

			_, endpointsErr := queries.ListEndpoints(ctx, caller, "alice")

			requireBorrowerNotFound(t, namesErr)
			requireBorrowerNotFound(t, endpointsErr)

			if inventory.reads != 0 {
				t.Fatalf("unauthorized inventory reads: %d", inventory.reads)
			}
		})
	}
}

func requireBorrowerNotFound(t *testing.T, err error) {
	t.Helper()

	problem, ok := apperror.As(err)
	if !ok || problem.Kind != apperror.KindNotFound || problem.Code != "borrower.not_found" {
		t.Fatalf("expected borrower.not_found, got %v", err)
	}
}

func TestListAuthorizationErrors(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name     string
		err      error
		wantCode string
	}{
		{"not found", fmt.Errorf("lookup: %w", apperror.NotFound("membership.not_found")), "borrower.not_found"},
		{"internal", errIdentityUnavailable, ""},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			inventory := &inventoryFixture{}
			queries := app.NewQueries(
				inventory,
				inventory,
				accessFixture{err: testCase.err},
				clock.Func(time.Now),
			)
			ctx := appactor.WithPrincipal(t.Context(), appactor.Principal{UserID: "alice"})

			_, err := queries.ListPublicNames(ctx, appactor.Principal{UserID: "alice"}, "alice")
			if testCase.wantCode == "" {
				if !errors.Is(err, errIdentityUnavailable) {
					t.Fatalf("expected internal error, got %v", err)
				}
			} else {
				problem, ok := apperror.As(err)
				if !ok || problem.Code != testCase.wantCode {
					t.Fatalf("expected %s, got %v", testCase.wantCode, err)
				}
			}

			if inventory.reads != 0 {
				t.Fatal("inventory read after authorization error")
			}
		})
	}
}
