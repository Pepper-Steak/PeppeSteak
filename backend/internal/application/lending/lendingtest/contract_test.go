package lendingtest_test

import (
	"testing"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
)

func TestStoreContract(t *testing.T) {
	t.Parallel()

	lendingtest.RunStoreContract(t, func(*testing.T) app.Store { return lendingtest.NewStore() })
}
