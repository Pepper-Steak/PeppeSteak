package idempotency_test

import (
	"strings"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/idempotency"
)

func TestValidateKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		key   string
		valid bool
	}{
		{name: "empty", key: "", valid: false},
		{name: "too short", key: strings.Repeat("a", 7), valid: false},
		{name: "shortest", key: strings.Repeat("a", 8), valid: true},
		{name: "multibyte counted by rune", key: strings.Repeat("\u00e9", 8), valid: true},
		{name: "longest", key: strings.Repeat("a", 128), valid: true},
		{name: "too long", key: strings.Repeat("a", 129), valid: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := idempotency.ValidateKey(test.key)
			if test.valid {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				return
			}

			problem, ok := apperror.As(err)
			if !ok || problem.Kind != apperror.KindInvalid ||
				problem.Code != "request.invalid_idempotency_key" ||
				problem.Field != "Idempotency-Key" {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
