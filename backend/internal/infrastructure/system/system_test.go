package system_test

import (
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/system"
)

func TestClockReturnsUTC(t *testing.T) {
	t.Parallel()

	if got := (system.Clock{}).Now().Location(); got != time.UTC {
		t.Fatalf("Now().Location() = %v, want UTC", got)
	}
}

func TestRandomTokenIsUniqueHex(t *testing.T) {
	t.Parallel()

	first, second := system.RandomToken(), system.RandomToken()
	if len(first) != 32 || first == second {
		t.Fatalf("RandomToken() = %q, %q; want two distinct 32-char tokens", first, second)
	}
}
