package processmanager_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/processmanager"
)

func TestRetryTransition(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	steps := []processmanager.RetryStep{
		{Name: "clone_template", Status: processmanager.Succeeded},
		{Name: "configure_cloud_init", Status: processmanager.Failed},
		{Name: "power_on", Status: processmanager.Pending},
	}

	for _, status := range []processmanager.Status{processmanager.Failed, processmanager.WaitingForInput} {
		for _, stopped := range []string{"", "configure_cloud_init"} {
			got, err := status.Retry(steps, stopped, now)
			want := processmanager.RetryTransition{
				Status:    processmanager.Pending,
				StepIndex: 1,
				UpdatedAt: now,
			}

			if err != nil || got != want {
				t.Errorf("retry(%s, %q) = %+v, %v", status, stopped, got, err)
			}
		}
	}

	for _, status := range []processmanager.Status{
		processmanager.Pending, processmanager.Running, processmanager.Succeeded, processmanager.Canceled,
	} {
		_, err := status.Retry(steps, "configure_cloud_init", now)
		if !errors.Is(err, processmanager.ErrNotRetryable) {
			t.Errorf("retry(%s) = %v, want ErrNotRetryable", status, err)
		}
	}

	_, err := processmanager.Failed.Retry(steps, "clone_template", now)
	if !errors.Is(err, processmanager.ErrInvalidRetryProgress) {
		t.Fatalf("retry at confirmed step = %v, want invalid progress", err)
	}
}

func TestLendingAllowsStep(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	for _, test := range []struct {
		state string
		step  string
		until time.Time
		want  bool
	}{
		{"active", "power_on", now.Add(time.Minute), true},
		{"active", "power_on", now, false},
		{"paused", "power_on", now.Add(time.Minute), false},
		{"paused", "allow_port", now.Add(time.Minute), false},
		{"paused", "apply_route", now.Add(time.Minute), false},
		{"active", "restore_power", now.Add(time.Minute), true},
		{"active", "restore_routes", now.Add(time.Minute), true},
		{"active", "allow_bastion", now.Add(time.Minute), true},
		{"active", "restore_power", now, false},
		{"paused", "restore_power", now.Add(time.Minute), false},
		{"paused", "restore_routes", now.Add(time.Minute), false},
		{"paused", "allow_bastion", now.Add(time.Minute), false},
		{"paused", "remove_route", now.Add(time.Minute), true},
		{"terminating", "restore_routes", time.Time{}, false},
		{"terminated", "configure_firewall", time.Time{}, false},
		{"terminated", "apply_route", time.Time{}, false},
		{"terminated", "allow_bastion", time.Time{}, false},
		{"terminated", "power_on", time.Time{}, false},
		{"terminated", "unknown_step", time.Time{}, false},
		{"terminating", "remove_route", time.Time{}, true},
		{"terminated", "delete_dns_record", time.Time{}, true},
		{"terminated", "start_cooldown", time.Time{}, true},
	} {
		lending := processmanager.LendingProgress{State: test.state, ExpiresAt: test.until}
		got, err := lending.CanRunStep(test.step, now)

		if err != nil || got != test.want {
			t.Errorf("%s / %s = %t, %v", test.state, test.step, got, err)
		}
	}
}
