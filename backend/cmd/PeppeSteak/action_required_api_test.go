package main

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actionrequired"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	applending "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/actionrequired"
	domainidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	domainlending "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/actionrequired"
	prescompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	preslending "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const actionPath = "/admin/action-required"

const privateSourceMessage = "provider returned a private token"

type actionStore struct {
	snapshot *domain.Snapshot
	err      error
	reads    atomic.Int32
}

func (store *actionStore) Load(context.Context, time.Time) (*domain.Snapshot, error) {
	store.reads.Add(1)

	return store.snapshot, store.err
}

type actionUsers struct{ domainidentity.Repository }

func (actionUsers) FindByID(
	_ context.Context,
	id domainidentity.UserID,
) (domainidentity.User, error) {
	role := domainidentity.RoleBorrower
	if id == "owner" {
		role = domainidentity.RoleOwner
	}

	return domainidentity.RestoreUser(id, string(id), role, nil, 1), nil
}

type actionSessions struct{}

func (actionSessions) Authenticate(_ context.Context, token string) (identity.Principal, error) {
	role := "borrower"
	if token == "org-admin" {
		role = "organization_admin"
	}

	return identity.Principal{UserID: token, Role: role}, nil
}

func newActionClient(
	t *testing.T,
	store app.Store,
	lendings *applending.Service,
	now time.Time,
) *apiClient {
	t.Helper()

	ownerAccess := identity.NewService(actionUsers{}, nil, nil, nil, nil)
	service := app.NewService(store, ownerAccess, func() time.Time { return now })
	server := httpapi.NewServer(nil, preslending.NewHandler(lendings), nil, prescompute.Handler{}).
		WithActionRequired(pres.NewHandler(service))
	listener := httptest.NewServer(httpapi.NewHandler(httpapi.Config{
		Server:        server,
		Authenticator: actionSessions{},
		AllowedOrigin: testOrigin,
		Logger:        slog.New(slog.DiscardHandler),
	}))
	t.Cleanup(listener.Close)

	return &apiClient{t: t, server: listener}
}

func TestActionRequiredAuthorizationAndFailures(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	store := &actionStore{
		snapshot: &domain.Snapshot{},
		err:      apperror.New(apperror.KindInvalid, "provider.error", privateSourceMessage),
	}
	api := newActionClient(t, store, nil, now)

	requireProblem(t, api.raw(http.MethodGet, "/api/v1"+actionPath, nil, nil),
		http.StatusUnauthorized, "auth.unauthenticated")

	for _, user := range []string{"alice", "org-admin"} {
		requireProblem(t, api.as(user, http.MethodGet, actionPath, nil),
			http.StatusForbidden, "auth.owner_required")
	}

	if got := store.reads.Load(); got != 0 {
		t.Fatalf("unauthorized requests read the store %d times", got)
	}

	failure := api.as("owner", http.MethodGet, actionPath, nil)
	requireProblem(t, failure, http.StatusInternalServerError, "internal")

	if strings.Contains(string(failure.body), privateSourceMessage) {
		t.Fatalf("provider error leaked into response: %s", failure.body)
	}

	unconnected := newActionClient(t, nil, nil, now)
	requireProblem(t, unconnected.as("owner", http.MethodGet, actionPath, nil),
		http.StatusNotImplemented, "api.not_implemented")
}

func TestActionRequiredEmptyList(t *testing.T) {
	t.Parallel()

	api := newActionClient(t, &actionStore{snapshot: &domain.Snapshot{}}, nil, time.Unix(1000, 0))

	res := api.as("owner", http.MethodGet, actionPath, nil)
	if res.status != http.StatusOK || strings.TrimSpace(string(res.body)) != `{"items":[]}` {
		t.Fatalf("empty action list: %d %s", res.status, res.body)
	}
}

func TestActionRequiredReturnsAllReasonsAndOperationReference(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	snapshot := actionSnapshot(now)
	lendings := actionTestLending(t, &snapshot.Operations[0], now)
	api := newActionClient(t, &actionStore{snapshot: snapshot}, lendings, now)

	res := api.as("owner", http.MethodGet, actionPath, nil)
	if res.status != http.StatusOK {
		t.Fatalf("action list: %d %s", res.status, res.body)
	}

	var list openapi.ActionRequiredList

	res.json(t, &list)
	items := assertActionResponse(t, &list, now)
	failed := items[domain.OperationRetryLimitReached]

	detail := api.as("owner", http.MethodGet, "/operations/"+url.PathEscape(*failed.Target.Id), nil)
	if detail.status != http.StatusOK {
		t.Fatalf("operation detail: %d %s", detail.status, detail.body)
	}

	var operation openapi.Operation

	detail.json(t, &operation)

	if operation.Id != *failed.Target.Id || string(operation.Status) != "failed" {
		t.Fatalf("unexpected linked operation: %+v", operation)
	}
}

func assertActionResponse(
	t *testing.T,
	list *openapi.ActionRequiredList,
	now time.Time,
) map[domain.Reason]openapi.ActionRequiredItem {
	t.Helper()

	want := map[domain.Reason]string{
		domain.OperationRetryLimitReached:        "operation",
		domain.OperationWaitingForInput:          "operation",
		domain.PublicationCertificateUnavailable: "endpoint",
		domain.StateDriftUnrecoverable:           "resource",
		domain.ComputeHostUnreachable:            "compute_host",
		domain.WorkerStopped:                     "worker",
		domain.SecretExpiring:                    "secret",
		domain.DatacenterFirewallDisabled:        "compute_host",
		domain.StorageUsageHigh:                  "storage",
		domain.OrganizationApplicationPending:    "organization",
		domain.OrganizationWithoutAdmin:          "organization",
		domain.GitHubOrgSyncFailed:               "organization",
		domain.GitHubOrgLinkLost:                 "organization",
	}
	if len(list.Items) != len(want) {
		t.Fatalf("got %d items, want %d", len(list.Items), len(want))
	}

	items := make(map[domain.Reason]openapi.ActionRequiredItem, len(want))

	for index := range list.Items {
		item := &list.Items[index]
		reason := domain.Reason(item.Reason)
		kind, found := want[reason]

		if !found || string(item.Target.Type) != kind || item.Id == "" ||
			item.Summary == "" || !item.DetectedAt.Equal(now.Add(-time.Minute)) {
			t.Fatalf("unexpected action item: %+v", item)
		}

		if _, duplicate := items[reason]; duplicate {
			t.Fatalf("duplicate reason %s", reason)
		}

		if kind == "operation" && item.Target.Id == nil {
			t.Fatalf("missing target ID for %s", reason)
		}

		items[reason] = *item
	}

	drift := items[domain.StateDriftUnrecoverable]
	if drift.Target.Id != nil || drift.Target.Name == nil || *drift.Target.Name != "VM" {
		t.Fatalf("unexpected optional resource target: %+v", drift.Target)
	}

	worker := items[domain.WorkerStopped]
	secret := items[domain.SecretExpiring]
	storage := items[domain.StorageUsageHigh]

	if worker.Target.Id != nil || worker.Target.Name != nil || worker.Details != nil ||
		secret.Target.Name != nil || secret.Details != nil ||
		storage.Target.Name == nil || storage.Details == nil || *storage.Details != "92.5%" {
		t.Fatalf(
			"unexpected optional fields: worker=%+v secret=%+v storage=%+v",
			worker,
			secret,
			storage,
		)
	}

	return items
}

func actionSnapshot(now time.Time) *domain.Snapshot {
	detected := now.Add(-time.Minute)

	return &domain.Snapshot{
		Operations: []domain.Operation{
			{ID: "stopped-operation", Status: "failed", StoppedAt: detected},
			{ID: "waiting-operation", Status: "waiting_for_input", StoppedAt: detected},
		},
		Observations: []domain.Observation{
			{
				Reason:     domain.PublicationCertificateUnavailable,
				Target:     domain.Reference{ID: "web"},
				Present:    true,
				DetectedAt: detected,
			},
			{
				Reason:     domain.StateDriftUnrecoverable,
				Target:     domain.Reference{Name: "VM"},
				Present:    true,
				DetectedAt: detected,
			},
			{
				Reason:     domain.ComputeHostUnreachable,
				Target:     domain.Reference{ID: "host-a"},
				Present:    true,
				DetectedAt: detected,
			},
			{
				Reason:     domain.DatacenterFirewallDisabled,
				Target:     domain.Reference{ID: "host-b"},
				Present:    true,
				DetectedAt: detected,
			},
		},
		Worker: &domain.WorkerRun{LastRunAt: now.Add(-2 * time.Minute), MaxSilence: time.Minute},
		Secrets: []domain.SecretSchedule{
			{ID: "provider-credential", RotateAt: now.AddDate(0, 0, 20), ObservedAt: detected},
		},
		Storage: []domain.StorageUsage{
			{
				Target:     domain.Reference{ID: "local-lvm", Name: "Local LVM"},
				Percent:    92.5,
				ObservedAt: detected,
			},
		},
		Organizations: actionOrganizations(detected),
	}
}

func actionOrganizations(detectedAt time.Time) []domain.Organization {
	return []domain.Organization{
		{
			Target:    domain.Reference{ID: "applicant"},
			Kind:      "invitation",
			Status:    "pending",
			AppliedAt: detectedAt,
		},
		{
			Target: domain.Reference{ID: "no-admin"}, Kind: "invitation", Status: "approved",
			Admins: &domain.AdministratorObservation{Present: false, CheckedAt: detectedAt},
		},
		{
			Target: domain.Reference{ID: "sync-failed"}, Kind: "github_org", Status: "approved",
			GitHub: &domain.GitHubObservation{State: "failed", DetectedAt: detectedAt},
		},
		{
			Target: domain.Reference{ID: "link-lost"}, Kind: "github_org", Status: "approved",
			GitHub: &domain.GitHubObservation{State: "link_lost", DetectedAt: detectedAt},
		},
	}
}

func actionTestLending(
	t *testing.T,
	operation *domain.Operation,
	now time.Time,
) *applending.Service {
	t.Helper()

	borrower, err := domainlending.NewBorrower("alice", "")
	if err != nil {
		t.Fatal(err)
	}

	quota, err := domainlending.NewResources(2, 2048, 20, 1, 0)
	if err != nil {
		t.Fatal(err)
	}

	lease, err := domainlending.New("lease", borrower, now.Add(time.Hour), quota, now)
	if err != nil {
		t.Fatal(err)
	}

	store := lendingtest.NewStore()
	store.Lendings[lease.ID()] = lease
	store.Receipts[[2]string{"owner", "pause-key"}] = applending.Receipt{
		Key: "pause-key",
		Operation: applending.OperationRecord{
			ID: operation.ID, ActorID: "owner", Kind: string(applending.Pause),
			TargetID: string(lease.ID()), Status: operation.Status, CreatedAt: operation.StoppedAt,
		},
	}
	access := &lendingtest.Access{
		Profiles: map[string]identity.MeView{"owner": {ID: "owner", Role: "owner"}},
	}

	return applending.NewService(
		store,
		access,
		&lendingtest.Clock{Time: now},
		&lendingtest.IDs{},
		nil,
	)
}
