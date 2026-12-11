package retry_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/retry"
)

var (
	errConflict = errors.New("conflict")
	errOther    = errors.New("other")
)

func TestOnConflictRetriesOnlyConflicts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		results   []error
		wantCalls int
		wantErr   error
		wantValue int
	}{
		{name: "success", results: []error{nil}, wantCalls: 1, wantErr: nil, wantValue: 1},
		{
			name:      "conflict then success",
			results:   []error{errConflict, nil},
			wantCalls: 2,
			wantErr:   nil,
			wantValue: 2,
		},
		{
			name:      "other error",
			results:   []error{errOther},
			wantCalls: 1,
			wantErr:   errOther,
			wantValue: 1,
		},
		{
			name:      "wrapped conflict then other",
			results:   []error{fmt.Errorf("wrapped: %w", errConflict), errOther},
			wantCalls: 2,
			wantErr:   errOther,
			wantValue: 2,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			calls := 0

			value, err := retry.OnConflict(errConflict, func() (int, error) {
				calls++

				return calls, test.results[calls-1]
			})
			if calls != test.wantCalls || !errors.Is(err, test.wantErr) || value != test.wantValue {
				t.Fatalf("calls=%d value=%d err=%v", calls, value, err)
			}
		})
	}
}

func TestOnConflictReturnsConcurrentUpdateWhenExhausted(t *testing.T) {
	t.Parallel()

	calls := 0
	err := retry.Run(errConflict, func() error {
		calls++

		return errConflict
	})

	problem, ok := apperror.As(err)
	if calls != retry.MaxAttempts || !ok ||
		problem.Kind != apperror.KindConflict || problem.Code != "request.concurrent_update" {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
