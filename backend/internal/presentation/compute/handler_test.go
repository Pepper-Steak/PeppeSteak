package compute_test

import (
	"context"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

func TestHandlerRejectsMissingBody(t *testing.T) {
	t.Parallel()

	handler := compute.Handler{Service: nil}
	ctx := context.Background()

	_, createErr := handler.CreateInstance(ctx, openapi.CreateInstanceRequestObject{})
	_, updateErr := handler.UpdateInstance(ctx, openapi.UpdateInstanceRequestObject{})

	for _, testCase := range []struct {
		name string
		err  error
	}{
		{name: "create", err: createErr},
		{name: "update", err: updateErr},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			problem, ok := apperror.As(testCase.err)
			if !ok || problem.Kind != apperror.KindInvalid ||
				problem.Code != "request.body_required" {
				t.Fatalf("unexpected error: %v", testCase.err)
			}
		})
	}
}
