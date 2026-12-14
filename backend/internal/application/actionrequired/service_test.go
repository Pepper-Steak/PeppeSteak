package actionrequired_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actionrequired"
	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/actionrequired"
)

type lenders struct{ lender bool }

func (l lenders) IsLender(context.Context, appactor.Principal) (bool, error) {
	return l.lender, nil
}

type denials struct{ events []appaudit.Event }

func (d *denials) Record(_ context.Context, event *appaudit.Event) {
	d.events = append(d.events, *event)
}

type snapshotReader struct {
	snapshot *domain.Snapshot
	err      error
	calls    int
	at       time.Time
}

func (reader *snapshotReader) Load(_ context.Context, now time.Time) (*domain.Snapshot, error) {
	reader.calls++
	reader.at = now

	return reader.snapshot, reader.err
}

func TestListAuthorizesBeforeReading(t *testing.T) {
	t.Parallel()

	store := &snapshotReader{}
	audit := &denials{}
	service := app.NewService(store, lenders{lender: false}, clock.Func(time.Now), audit)

	_, err := service.List(t.Context(), appactor.Principal{})
	assertProblem(t, err, "auth.unauthenticated")

	ctx := appactor.WithPrincipal(t.Context(), appactor.Principal{UserID: "member", Role: "owner"})

	_, err = service.List(ctx, appactor.Principal{UserID: "member", Role: "owner"})
	assertProblem(t, err, "auth.owner_required")

	if store.calls != 0 {
		t.Fatalf("unauthorized requests read the source %d times", store.calls)
	}

	if len(audit.events) != 1 || audit.events[0].Action != "authorization.denied" ||
		audit.events[0].Target != "action_required" {
		t.Fatalf("denial audit = %+v", audit.events)
	}
}

var errSource = errors.New("source failed")

func TestListReturnsFindingsFromDifferentSources(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	detectedAt := now.Add(-time.Minute)
	ctx := appactor.WithPrincipal(t.Context(), appactor.Principal{UserID: "owner"})
	reader := &snapshotReader{snapshot: &domain.Snapshot{
		Operations: []domain.Operation{{ID: "op", Status: "failed", StoppedAt: detectedAt}},
		Storage: []domain.StorageUsage{
			{
				Target: domain.Reference{
					ID:   "pool",
					Name: "VM storage",
				},
				Percent:    81,
				ObservedAt: detectedAt,
			},
		},
	}}
	service := app.NewService(
		reader,
		lenders{lender: true},
		clock.Func(func() time.Time { return now }),
		nil,
	)

	items, err := service.List(ctx, appactor.Principal{UserID: "owner"})
	if err != nil || len(items) != 2 {
		t.Fatalf("aggregated findings = %v, %v", items, err)
	}

	operation, storage := &items[0], &items[1]
	if operation.Reason != string(domain.OperationRetryLimitReached) ||
		operation.TargetKind != "operation" || operation.TargetID != "op" ||
		!operation.DetectedAt.Equal(detectedAt) ||
		storage.Reason != string(domain.StorageUsageHigh) || storage.TargetID != "pool" ||
		storage.TargetName != "VM storage" {
		t.Fatalf("aggregated findings = %+v", items)
	}
}

func TestListUsesSnapshotAndReportsSourceFailures(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	ctx := appactor.WithPrincipal(
		t.Context(),
		appactor.Principal{UserID: "owner", Role: "borrower"},
	)
	reader := &snapshotReader{snapshot: &domain.Snapshot{}}
	service := app.NewService(
		reader,
		lenders{lender: true},
		clock.Func(func() time.Time { return now }),
		nil,
	)

	items, err := service.List(ctx, appactor.Principal{UserID: "owner"})
	if err != nil || items == nil || len(items) != 0 || reader.calls != 1 || !reader.at.Equal(now) {
		t.Fatalf("empty connected snapshot = %v, %v; source %+v", items, err, reader)
	}

	reader.err = errSource

	items, err = service.List(ctx, appactor.Principal{UserID: "owner"})
	if _, ok := apperror.As(err); ok || !errors.Is(err, errSource) || items != nil {
		t.Fatalf("source failure must keep its cause for the log only = %v, %v", items, err)
	}

	reader.err = apperror.New(apperror.KindInvalid, "provider.error", "private detail")

	_, err = service.List(ctx, appactor.Principal{UserID: "owner"})
	if _, ok := apperror.As(err); ok || strings.Contains(err.Error(), "private detail") {
		t.Fatalf("source problem must not become the response = %v", err)
	}

	reader.err, reader.snapshot = nil, nil

	_, err = service.List(ctx, appactor.Principal{UserID: "owner"})
	assertProblem(t, err, "api.not_implemented")

	reader.snapshot = &domain.Snapshot{Worker: &domain.WorkerRun{LastRunAt: now}}

	_, err = service.List(ctx, appactor.Principal{UserID: "owner"})
	assertProblem(t, err, "api.not_implemented")
}

func assertProblem(t *testing.T, err error, code string) {
	t.Helper()

	problem, ok := apperror.As(err)
	if !ok || problem.Code != code {
		t.Fatalf("error = %v, want %s", err, code)
	}
}
