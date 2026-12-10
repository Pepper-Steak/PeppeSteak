package lending_test

import (
	"testing"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
)

func TestIsTerminatedStatus(t *testing.T) {
	t.Parallel()

	for status, want := range map[string]bool{
		"terminated":  true,
		"active":      false,
		"paused":      false,
		"terminating": false,
		"":            false,
	} {
		if got := app.IsTerminatedStatus(status); got != want {
			t.Errorf("IsTerminatedStatus(%q) = %v, want %v", status, got, want)
		}
	}
}
