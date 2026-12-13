package processmanager_test

import (
	"slices"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
)

func TestPendingStepsKeepsOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		names []string
		want  []processmanager.OperationStepView
	}{
		{name: "no steps", names: nil, want: []processmanager.OperationStepView{}},
		{
			name:  "ordered steps",
			names: []string{"power_off", "power_on"},
			want: []processmanager.OperationStepView{
				{Name: "power_off", Status: processmanager.StatusPending},
				{Name: "power_on", Status: processmanager.StatusPending},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := processmanager.PendingSteps(test.names...)
			if !slices.Equal(got, test.want) {
				t.Fatalf("PendingSteps(%v) = %v, want %v", test.names, got, test.want)
			}
		})
	}
}
