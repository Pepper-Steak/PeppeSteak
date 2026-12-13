package unavailable_test

import (
	"errors"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/unavailable"
)

func TestStoreReturnsNotImplementedWithoutCallingFn(t *testing.T) {
	t.Parallel()

	called := false
	store := unavailable.Store[struct{}]{Reason: "store is unavailable"}

	err := store.Transact(t.Context(), func(struct{}) error {
		called = true

		return nil
	})

	var appErr *apperror.Error
	if called || !errors.As(err, &appErr) || appErr.Kind != apperror.KindUnavailable ||
		appErr.Message != "store is unavailable" {
		t.Fatalf("Transact() called=%v err=%v; want unavailable without calling fn", called, err)
	}
}
