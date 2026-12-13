package retry_test

import (
	"context"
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

type fakeStore struct {
	results []error
	calls   int
}

func (s *fakeStore) Transact(_ context.Context, fn func(*fakeStore) error) error {
	err := fn(s)
	if err != nil {
		return err
	}

	result := s.results[s.calls-1]

	return result
}

func TestInTransactionRetriesConflictsWithNewTransaction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		results   []error
		wantCalls int
		wantErr   error
		wantValue int
	}{
		{name: "commit", results: []error{nil}, wantCalls: 1, wantErr: nil, wantValue: 1},
		{
			name:      "conflict then commit",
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
			wantValue: 0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			store := &fakeStore{results: test.results, calls: 0}

			got, err := retry.InTransaction(
				t.Context(), store, errConflict,
				func(tx *fakeStore) (int, error) {
					tx.calls++

					return tx.calls, nil
				},
			)
			if !errors.Is(err, test.wantErr) || got != test.wantValue ||
				store.calls != test.wantCalls {
				t.Fatalf(
					"InTransaction() = %d, %v after %d calls; want %d, %v after %d",
					got, err, store.calls, test.wantValue, test.wantErr, test.wantCalls,
				)
			}
		})
	}
}
