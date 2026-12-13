package processmanager_test

import (
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/processmanager"
)

func TestOperationStatus(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name                string
		status              processmanager.Status
		valid, allowsReason bool
	}{
		{name: "pending", status: processmanager.Pending, valid: true},
		{name: "running", status: processmanager.Running, valid: true},
		{name: "succeeded", status: processmanager.Succeeded, valid: true},
		{name: "failed", status: processmanager.Failed, valid: true, allowsReason: true},
		{name: "waiting for input", status: processmanager.WaitingForInput, valid: true, allowsReason: true},
		{name: "canceled", status: processmanager.Canceled, valid: true, allowsReason: true},
		{name: "unexpected", status: "unexpected"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if testCase.status.Valid() != testCase.valid ||
				testCase.status.AllowsFailure() != testCase.allowsReason {
				t.Errorf("unexpected contract for %q", testCase.status)
			}
		})
	}
}

func TestValidFailureCode(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name string
		code string
		want bool
	}{
		{name: "compute host code", code: "compute_host.unreachable", want: true},
		{name: "operation code", code: "operation.instance.canceled", want: true},
		{name: "empty", code: ""},
		{name: "message with spaces", code: "api.timeout: backend host did not respond"},
		{name: "free form message", code: "network timeout"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if processmanager.ValidFailureCode(testCase.code) != testCase.want {
				t.Errorf("unexpected validation result for %q", testCase.code)
			}
		})
	}
}
