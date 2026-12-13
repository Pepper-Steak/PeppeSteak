package actionrequired_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/actionrequired"
)

func TestActionThresholds(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.December, 9, 0, 0, 0, 0, time.UTC)
	deadline := now.AddDate(0, 0, 30)
	before := now.Add(-time.Minute)
	snapshot := domain.Snapshot{
		Secrets: []domain.SecretSchedule{
			{ID: "expiry", ExpiresAt: deadline, ObservedAt: before},
			{ID: "rotation", RotateAt: deadline, ObservedAt: before},
			{ID: "far", ExpiresAt: deadline.Add(time.Second), RotateAt: deadline.Add(time.Hour)},
			{ID: "unscheduled"},
		},
		Storage: []domain.StorageUsage{
			{Target: domain.Reference{ID: "exact"}, Percent: 80},
			{Target: domain.Reference{ID: "above"}, Percent: 80.01, ObservedAt: before},
		},
		Worker: &domain.WorkerRun{LastRunAt: now.Add(-time.Minute), MaxSilence: time.Minute},
	}

	assertItems(t, &snapshot, now, []string{
		"secret_expiring:expiry", "secret_expiring:rotation", "storage_usage_high:above",
	})

	snapshot.Worker.LastRunAt = before.Add(-time.Second)

	items := assertItems(t, &snapshot, now, []string{
		"worker_stopped",
		"secret_expiring:expiry",
		"secret_expiring:rotation",
		"storage_usage_high:above",
	})
	if !items[0].DetectedAt.Equal(now.Add(-time.Second)) || !items[1].DetectedAt.Equal(before) {
		t.Fatalf("unexpected detection timestamps: %+v", items)
	}

	snapshot.Worker.MaxSilence = 0

	_, err := snapshot.Items(now)
	if !errors.Is(err, domain.ErrWorkerPolicyUnavailable) {
		t.Fatalf("missing Worker threshold = %v", err)
	}
}

func TestOrganizationAndOperationRecovery(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	adminMissing := &domain.AdministratorObservation{Present: false, CheckedAt: now}
	adminPresent := &domain.AdministratorObservation{Present: true, CheckedAt: now}
	syncFailed := &domain.GitHubObservation{State: "failed", DetectedAt: now}
	lost := &domain.GitHubObservation{State: "link_lost", DetectedAt: now}
	snapshot := domain.Snapshot{
		Operations: []domain.Operation{
			{ID: "failed", Status: "failed", StoppedAt: now},
			{ID: "waiting", Status: "waiting_for_input", StoppedAt: now},
			{ID: "pending", Status: "pending"},
			{ID: "running", Status: "running"},
			{ID: "done", Status: "succeeded"},
			{ID: "canceled", Status: "canceled"},
		},
		Organizations: []domain.Organization{
			{
				Target:    domain.Reference{ID: "invite"},
				Kind:      "invitation",
				Status:    "pending",
				AppliedAt: now,
			},
			{
				Target: domain.Reference{ID: "missing"},
				Kind:   "invitation",
				Status: "approved",
				Admins: adminMissing,
			},
			{
				Target: domain.Reference{ID: "active"},
				Kind:   "invitation",
				Status: "approved",
				Admins: adminPresent,
			},
			{
				Target: domain.Reference{ID: "failed"},
				Kind:   "github_org",
				Status: "approved",
				Admins: adminMissing,
				GitHub: syncFailed,
			},
			{
				Target: domain.Reference{ID: "lost"},
				Kind:   "github_org",
				Status: "approved",
				GitHub: lost,
			},
			{
				Target: domain.Reference{ID: "unobserved"},
				Kind:   "github_org",
				Status: "approved",
				Admins: adminMissing,
			},
			{Target: domain.Reference{ID: "withdrawn"}, Kind: "invitation", Status: "withdrawn"},
			{Target: domain.Reference{ID: "rejected"}, Kind: "invitation", Status: "rejected"},
		},
		Observations: []domain.Observation{
			{
				Reason:  domain.DatacenterFirewallDisabled,
				Target:  domain.Reference{ID: "host"},
				Present: false,
			},
		},
	}

	assertItems(t, &snapshot, now, []string{
		"operation_retry_limit_reached:failed", "operation_waiting_for_input:waiting",
		"organization_application_pending:invite", "organization_without_admin:missing",
		"github_org_sync_failed:failed", "github_org_link_lost:lost",
	})

	snapshot.Operations[0].Status = "running"
	snapshot.Operations[1].Status = "succeeded"
	snapshot.Organizations[0].Status = "approved"
	snapshot.Organizations[0].Admins = adminPresent
	snapshot.Organizations[1].Admins = adminPresent
	syncFailed.State, lost.State = "synced", "synced"

	assertItems(t, &snapshot, now.Add(time.Hour), nil)
}

func TestOperationFindingNeedsIDAndDetectionTime(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()

	tests := []struct {
		name      string
		operation domain.Operation
	}{
		{name: "missing detection time", operation: domain.Operation{ID: "op", Status: "failed"}},
		{name: "missing id", operation: domain.Operation{Status: "failed", StoppedAt: now}},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			operation := testCase.operation
			snapshot := domain.Snapshot{Operations: []domain.Operation{operation}}

			_, err := snapshot.Items(now)
			if !errors.Is(err, domain.ErrInvalidObservation) {
				t.Fatalf("incomplete operation %+v = %v", operation, err)
			}
		})
	}
}

func assertItems(t *testing.T, s *domain.Snapshot, now time.Time, want []string) []domain.Item {
	t.Helper()

	items, err := s.Items(now)
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]string, 0, len(items))
	for index := range items {
		ids = append(ids, items[index].ID)
	}

	if !slices.Equal(ids, want) {
		t.Fatalf("items = %v, want %v", ids, want)
	}

	return items
}
