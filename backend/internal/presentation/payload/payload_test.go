package payload_test

import (
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/payload"
)

func TestBodyRequired(t *testing.T) {
	t.Parallel()

	problem, ok := apperror.As(payload.BodyRequired())
	if !ok || problem.Kind != apperror.KindInvalid ||
		problem.Code != "request.body_required" || problem.Field != "body" {
		t.Fatalf("unexpected error: %v", problem)
	}
}

func TestOptionalString(t *testing.T) {
	t.Parallel()

	if payload.OptionalString("") != nil {
		t.Fatal("empty string must be omitted")
	}

	got := payload.OptionalString("value")
	if got == nil || *got != "value" {
		t.Fatalf("got %v", got)
	}
}
