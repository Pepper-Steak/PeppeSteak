package actionrequired

import (
	"errors"
	"strconv"
	"time"
)

// ErrWorkerPolicyUnavailable means there is no configured criterion for the recorded heartbeat.
var ErrWorkerPolicyUnavailable = errors.New("worker stop criterion is unavailable")

// ErrInvalidObservation means a finding lacks source data needed for display.
var ErrInvalidObservation = errors.New("action required observation is invalid")

// Items evaluates only current issues and keeps source detection timestamps.
func (s *Snapshot) Items(now time.Time) ([]Item, error) {
	items := appendOperations(nil, s.Operations)
	items = appendObservations(items, s.Observations)

	items, err := appendWorker(items, s.Worker, now)
	if err != nil {
		return nil, err
	}

	items = appendSchedules(items, s, now)
	items = appendOrganizations(items, s.Organizations)

	for index := range items {
		if invalidItem(&items[index]) {
			return nil, ErrInvalidObservation
		}
	}

	return items, nil
}

func appendOperations(items []Item, operations []Operation) []Item {
	for _, operation := range operations {
		target := Reference{ID: operation.ID, Name: ""}

		switch operation.Status {
		case "failed":
			items = append(items, newItem(OperationRetryLimitReached, target, operation.StoppedAt))
		case "waiting_for_input":
			items = append(items, newItem(OperationWaitingForInput, target, operation.StoppedAt))
		default:
			continue
		}
	}

	return items
}

func appendObservations(items []Item, observations []Observation) []Item {
	for _, observation := range observations {
		if observation.Present && observedReason(observation.Reason) {
			items = append(
				items,
				newItem(observation.Reason, observation.Target, observation.DetectedAt),
			)
		}
	}

	return items
}

func observedReason(reason Reason) bool {
	return reason == PublicationCertificateUnavailable || reason == StateDriftUnrecoverable ||
		reason == ComputeHostUnreachable || reason == DatacenterFirewallDisabled
}

func appendWorker(items []Item, worker *WorkerRun, now time.Time) ([]Item, error) {
	if worker == nil || worker.LastRunAt.IsZero() {
		return items, nil
	}

	if worker.MaxSilence <= 0 {
		return nil, ErrWorkerPolicyUnavailable
	}

	threshold := worker.LastRunAt.Add(worker.MaxSilence)
	if now.After(threshold) {
		items = append(items, newItem(WorkerStopped, Reference{ID: "", Name: ""}, threshold))
	}

	return items, nil
}

func appendSchedules(items []Item, snapshot *Snapshot, now time.Time) []Item {
	const noticeDays = 30

	noticeUntil := now.UTC().AddDate(0, 0, noticeDays)

	for _, secret := range snapshot.Secrets {
		expiryDue := !secret.ExpiresAt.IsZero() && !secret.ExpiresAt.After(noticeUntil)
		rotationDue := !secret.RotateAt.IsZero() && !secret.RotateAt.After(noticeUntil)

		if expiryDue || rotationDue {
			target := Reference{ID: secret.ID, Name: ""}
			items = append(items, newItem(SecretExpiring, target, secret.ObservedAt))
		}
	}

	const storageWarningPercent = 80
	for _, usage := range snapshot.Storage {
		if usage.Percent > storageWarningPercent {
			item := newItem(StorageUsageHigh, usage.Target, usage.ObservedAt)
			item.Details = strconv.FormatFloat(usage.Percent, 'f', -1, 64) + "%"
			items = append(items, item)
		}
	}

	return items
}

func appendOrganizations(items []Item, organizations []Organization) []Item {
	for index := range organizations {
		org := &organizations[index]

		switch {
		case org.Kind == "invitation" && org.Status == "pending":
			items = append(
				items,
				newItem(OrganizationApplicationPending, org.Target, org.AppliedAt),
			)
		case org.Kind == "invitation" && org.Status == "approved":
			if org.Admins != nil && !org.Admins.Present {
				items = append(
					items,
					newItem(OrganizationWithoutAdmin, org.Target, org.Admins.CheckedAt),
				)
			}
		case org.Kind == "github_org" && org.Status == "approved":
			items = appendGitHub(items, org)
		default:
			continue
		}
	}

	return items
}

func appendGitHub(items []Item, org *Organization) []Item {
	if org.GitHub == nil {
		return items
	}

	switch org.GitHub.State {
	case "failed":
		return append(items, newItem(GitHubOrgSyncFailed, org.Target, org.GitHub.DetectedAt))
	case "link_lost":
		return append(items, newItem(GitHubOrgLinkLost, org.Target, org.GitHub.DetectedAt))
	default:
		return items
	}
}

func invalidItem(item *Item) bool {
	return item.DetectedAt.IsZero() || item.Summary == "" ||
		(item.Target.ID == "" && item.TargetKind == operationTargetKind)
}
