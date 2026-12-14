package publication_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

var errEndpointInventory = errors.New("endpoint inventory lookup failed")

type lendingEndpointInventory struct {
	byLending map[string][]domain.Endpoint
	err       error
	reads     []string
}

func (f *lendingEndpointInventory) ListLendingEndpoints(
	_ context.Context,
	lendingID string,
) ([]domain.Endpoint, error) {
	f.reads = append(f.reads, lendingID)
	if f.err != nil {
		return nil, f.err
	}

	items, exists := f.byLending[lendingID]
	if !exists {
		return nil, apperror.NotFound("inventory.lending_missing")
	}

	return items, nil
}

type lenderLookup struct {
	allowed bool
	err     error
}

func (f lenderLookup) IsLender(context.Context, actor.Principal) (bool, error) {
	return f.allowed, f.err
}

type publicationAudit struct{ events []audit.Event }

func (a *publicationAudit) Record(_ context.Context, event *audit.Event) {
	a.events = append(a.events, *event)
}

func TestAdminEndpointsListOnlyRequestedLending(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()

	saved, err := domain.RestoreEndpoint(&domain.EndpointSnapshot{
		ID: "service", PublicName: "demo", InstanceID: "vm", Port: 8080,
		DNS: domain.Ready, Route: domain.Failed, TLS: domain.Pending,
		ObservedAt: now, ActiveOperationID: "registration",
	})
	if err != nil {
		t.Fatal(err)
	}

	reader := &lendingEndpointInventory{byLending: map[string][]domain.Endpoint{
		"lease": {saved}, "empty": nil,
	}}
	queries := app.NewAdminEndpointQueries(reader, lenderLookup{allowed: true}, nil, nil)
	lender := actor.Principal{UserID: "owner"}

	items, err := queries.ListByLending(t.Context(), lender, "lease")
	if err != nil || len(items) != 1 || len(reader.reads) != 1 || reader.reads[0] != "lease" {
		t.Fatalf("list = %+v, %v; reads = %v", items, err, reader.reads)
	}

	want := app.EndpointView{
		ID:                "service",
		PublicName:        "demo",
		InstanceID:        "vm",
		Port:              8080,
		DNS:               "ready",
		Route:             "failed",
		TLS:               "pending",
		ObservedAt:        now,
		ActiveOperationID: "registration",
	}
	if items[0] != want {
		t.Fatalf("endpoint = %+v, want %+v", items[0], want)
	}

	items, err = queries.ListByLending(t.Context(), lender, "empty")
	if err != nil || items == nil || len(items) != 0 {
		t.Fatalf("empty lending = %+v, %v", items, err)
	}
}

func TestAdminEndpointsAuthorizeBeforeReading(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()

	for _, lendingID := range []string{"lease", "missing"} {
		t.Run(lendingID, func(t *testing.T) {
			t.Parallel()

			reader := &lendingEndpointInventory{
				byLending: map[string][]domain.Endpoint{"lease": nil},
			}
			logger := &publicationAudit{}
			queries := app.NewAdminEndpointQueries(
				reader, lenderLookup{}, clock.Func(func() time.Time { return now }), logger,
			)
			items, err := queries.ListByLending(
				t.Context(),
				actor.Principal{UserID: "alice", Role: "owner"},
				lendingID,
			)

			problem, ok := apperror.As(err)
			if items != nil || !ok || problem.Kind != apperror.KindForbidden ||
				problem.Code != apperror.CodeAuthOwnerRequired || len(reader.reads) != 0 {
				t.Fatalf("list = %+v, %v; reads = %v", items, err, reader.reads)
			}

			if len(logger.events) != 1 || logger.events[0].Action != "authorization.denied" ||
				logger.events[0].Target != "endpoint" || logger.events[0].Reason != apperror.CodeAuthOwnerRequired {
				t.Fatalf("audit events = %+v", logger.events)
			}
		})
	}
}

func TestAdminEndpointsPropagateSourceErrors(t *testing.T) {
	t.Parallel()

	for _, accessErr := range []error{apperror.Unauthenticated(), errIdentityUnavailable} {
		reader := &lendingEndpointInventory{}
		queries := app.NewAdminEndpointQueries(reader, lenderLookup{err: accessErr}, nil, nil)

		items, err := queries.ListByLending(t.Context(), actor.Principal{}, "lease")
		if items != nil || !errors.Is(err, accessErr) || len(reader.reads) != 0 {
			t.Fatalf(
				"list = %+v, %v; reads = %v, want identity error %v",
				items,
				err,
				reader.reads,
				accessErr,
			)
		}
	}

	reader := &lendingEndpointInventory{}
	queries := app.NewAdminEndpointQueries(reader, lenderLookup{allowed: true}, nil, nil)
	lender := actor.Principal{UserID: "owner"}
	items, err := queries.ListByLending(t.Context(), lender, "missing")

	problem, ok := apperror.As(err)
	if items != nil || !ok || problem.Kind != apperror.KindNotFound ||
		problem.Code != apperror.CodeLendingNotFound {
		t.Fatalf("missing lending = %+v, %v", items, err)
	}

	reader.err = errEndpointInventory

	items, err = queries.ListByLending(t.Context(), lender, "lease")
	if items != nil || !errors.Is(err, reader.err) {
		t.Fatalf("failed reader = %+v, %v; want %v", items, err, reader.err)
	}
}
