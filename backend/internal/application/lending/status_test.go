package lending_test

import (
	"testing"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
)

func TestIsTerminatedStatus(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name   string
		status string
		want   bool
	}{
		{"terminated", "terminated", true},
		{"active", "active", false},
		{"paused", "paused", false},
		{"terminating", "terminating", false},
		{"empty", "", false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := app.IsTerminatedStatus(testCase.status); got != testCase.want {
				t.Errorf(
					"IsTerminatedStatus(%q) = %v, want %v",
					testCase.status,
					got,
					testCase.want,
				)
			}
		})
	}
}
