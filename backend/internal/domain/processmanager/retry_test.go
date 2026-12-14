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

	retryCases := []struct {
		name    string
		status  processmanager.Status
		stopped string
	}{
		{name: "failed from beginning", status: processmanager.Failed},
		{
			name:    "failed from stopped step",
			status:  processmanager.Failed,
			stopped: "configure_cloud_init",
		},
		{name: "waiting from beginning", status: processmanager.WaitingForInput},
		{
			name:    "waiting from stopped step",
			status:  processmanager.WaitingForInput,
			stopped: "configure_cloud_init",
		},
	}
	for _, testCase := range retryCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := testCase.status.Retry(steps, testCase.stopped, now)
			want := processmanager.RetryTransition{
				Status:    processmanager.Pending,
				StepIndex: 1,
				UpdatedAt: now,
			}

			if err != nil || got != want {
				t.Errorf("retry(%s, %q) = %+v, %v", testCase.status, testCase.stopped, got, err)
			}
		})
	}

	for _, testCase := range []struct {
		name   string
		status processmanager.Status
	}{
		{name: "pending", status: processmanager.Pending},
		{name: "running", status: processmanager.Running},
		{name: "succeeded", status: processmanager.Succeeded},
		{name: "canceled", status: processmanager.Canceled},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := testCase.status.Retry(steps, "configure_cloud_init", now)
			if !errors.Is(err, processmanager.ErrNotRetryable) {
				t.Errorf("retry(%s) = %v, want ErrNotRetryable", testCase.status, err)
			}
		})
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
		kind  string
		step  string
		until time.Time
		want  bool
	}{
		{"active", "start_instance", "power_on", now.Add(time.Minute), true},
		{"active", "start_instance", "power_on", now, false},
		{"paused", "start_instance", "power_on", now.Add(time.Minute), false},
		{"paused", "create_endpoint", "allow_port", now.Add(time.Minute), false},
		{"paused", "create_endpoint", "apply_route", now.Add(time.Minute), false},
		{"active", "resume_lending", "restore_power", now.Add(time.Minute), true},
		{"active", "resume_lending", "restore_routes", now.Add(time.Minute), true},
		{"active", "resume_lending", "allow_bastion", now.Add(time.Minute), true},
		{"active", "resume_lending", "restore_power", now, false},
		{"paused", "resume_lending", "restore_power", now.Add(time.Minute), false},
		{"paused", "resume_lending", "restore_routes", now.Add(time.Minute), false},
		{"paused", "resume_lending", "allow_bastion", now.Add(time.Minute), false},
		{"active", "pause_lending", "remove_routes", now.Add(time.Minute), false},
		{"active", "pause_lending", "block_bastion", now.Add(time.Minute), false},
		{"active", "pause_lending", "power_off_instances", now.Add(time.Minute), false},
		{"active", "pause_lending", "block_bastion", now, false},
		{"paused", "pause_lending", "block_bastion", now.Add(time.Minute), true},
		{"terminating", "pause_lending", "block_bastion", time.Time{}, true},
		{"terminated", "pause_lending", "block_bastion", time.Time{}, true},
		{"terminating", "terminate_lending", "block_bastion", time.Time{}, true},
		{"paused", "delete_endpoint", "remove_route", now.Add(time.Minute), true},
		{"terminating", "resume_lending", "restore_routes", time.Time{}, false},
		{"terminated", "create_instance", "configure_firewall", time.Time{}, false},
		{"terminated", "create_endpoint", "apply_route", time.Time{}, false},
		{"terminated", "resume_lending", "allow_bastion", time.Time{}, false},
		{"terminated", "start_instance", "power_on", time.Time{}, false},
		{"terminated", "delete_instance", "unknown_step", time.Time{}, false},
		{"terminating", "delete_endpoint", "remove_route", time.Time{}, true},
		{"terminated", "delete_endpoint", "delete_dns_record", time.Time{}, true},
		{"terminated", "terminate_lending", "start_cooldown", time.Time{}, true},
	} {
		t.Run(
			test.state+"/"+test.kind+"/"+test.step+"/"+test.until.Format(time.RFC3339Nano),
			func(t *testing.T) {
				t.Parallel()

				lending := processmanager.LendingProgress{
					State:     processmanager.LendingState(test.state),
					ExpiresAt: test.until,
				}
				got, err := lending.CanRunStep(test.kind, test.step, now)

				if err != nil || got != test.want {
					t.Errorf("%s / %s / %s = %t, %v", test.state, test.kind, test.step, got, err)
				}
			},
		)
	}
}
