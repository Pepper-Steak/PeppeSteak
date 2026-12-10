package processmanager_test

import (
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/processmanager"
)

func TestOperationStatus(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		status              processmanager.Status
		valid, allowsReason bool
	}{
		{processmanager.Pending, true, false},
		{processmanager.Running, true, false},
		{processmanager.Succeeded, true, false},
		{processmanager.Failed, true, true},
		{processmanager.WaitingForInput, true, true},
		{processmanager.Canceled, true, true},
		{"unexpected", false, false},
	} {
		if testCase.status.Valid() != testCase.valid ||
			testCase.status.AllowsFailure() != testCase.allowsReason {
			t.Errorf("unexpected contract for %q", testCase.status)
		}
	}
}

func TestValidFailureCode(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		code string
		want bool
	}{
		{"compute_host.unreachable", true},
		{"operation.instance.canceled", true},
		{"", false},
		{"api.timeout: backend host did not respond", false},
		{"network timeout", false},
	} {
		if processmanager.ValidFailureCode(testCase.code) != testCase.want {
			t.Errorf("unexpected validation result for %q", testCase.code)
		}
	}
}
