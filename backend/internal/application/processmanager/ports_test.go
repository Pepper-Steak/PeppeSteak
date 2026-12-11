package processmanager_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
)

func TestRequestIdentityEncodesPartsUnambiguously(t *testing.T) {
	t.Parallel()

	parts := []string{"publication", "a\"b", "line\nbreak"}
	identity := processmanager.NewRequestIdentity(parts...)

	var decoded []string

	err := json.Unmarshal([]byte(identity), &decoded)
	if err != nil || !slices.Equal(decoded, parts) {
		t.Fatalf("identity = %q, decoded = %v, err = %v", identity, decoded, err)
	}

	if processmanager.NewRequestIdentity("a", "bc") ==
		processmanager.NewRequestIdentity("ab", "c") {
		t.Fatal("different request parts have the same identity")
	}
}

func TestValidateReplayKeepsTheExistingProblemDetail(t *testing.T) {
	t.Parallel()

	receipt := processmanager.Receipt{
		Request: processmanager.NewRequestIdentity("compute", "start"),
	}

	err := processmanager.ValidateReplay(
		&receipt,
		processmanager.NewRequestIdentity("compute", "start"),
		"existing detail",
	)
	if err != nil {
		t.Fatalf("matching replay: %v", err)
	}

	err = processmanager.ValidateReplay(
		&receipt,
		processmanager.NewRequestIdentity("publication", "create"),
		"existing detail",
	)

	problem, ok := apperror.As(err)
	if !ok || problem.Kind != apperror.KindInvalid ||
		problem.Code != "request.idempotency_mismatch" || problem.Field != "Idempotency-Key" ||
		problem.Message != "existing detail" {
		t.Fatalf("problem = %+v, err = %v", problem, err)
	}
}
