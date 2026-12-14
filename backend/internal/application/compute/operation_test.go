package compute_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute/computetest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
)

func operationsNow() time.Time { return time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) }

func newOperations(store *computetest.Store, memberUntil time.Time) *compute.Operations {
	return compute.NewOperations(
		store,
		&computetest.Access{MemberUntil: memberUntil},
		appclock.Func(operationsNow),
	)
}

func TestFindOperationAuthorizesTheCaller(t *testing.T) {
	t.Parallel()

	team := processmanager.BorrowerData{Kind: "organization", ID: "team"}
	carol := processmanager.BorrowerData{Kind: "user", ID: "carol"}

	active, expired := operationsNow().Add(time.Hour), operationsNow()

	for _, testCase := range []struct {
		name, caller string
		owner        processmanager.BorrowerData
		memberUntil  time.Time
		found        bool
		wantErr      bool
	}{
		{"lender reads any operation", "owner", carol, active, true, false},
		{"member reads the organization's operation", "alice", team, active, true, false},
		{"borrower reads their own operation", "carol", carol, active, true, false},
		{"outsider", "mallory", team, active, false, true},
		{"member reads another borrower's operation", "alice", carol, active, false, true},
		{"membership has ended", "alice", team, expired, false, true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			store := newInstanceStore()
			store.Data.Operations["operation-1"] = processmanager.OperationView{
				ID:       "operation-1",
				Kind:     "create_instance",
				Borrower: testCase.owner,
				Status:   "queued",
			}

			view, found, err := newOperations(store, testCase.memberUntil).
				FindOperation(t.Context(), member(testCase.caller), "operation-1")
			if testCase.wantErr {
				requireCode(t, err, apperror.KindNotFound, apperror.CodeOperationNotFound)

				return
			}

			if err != nil || found != testCase.found || view.ID != "operation-1" {
				t.Fatalf("view = %+v, found = %t, error = %v", view, found, err)
			}
		})
	}
}

func TestFindOperationReportsAnUnknownID(t *testing.T) {
	t.Parallel()

	_, found, err := newOperations(newInstanceStore(), operationsNow()).
		FindOperation(t.Context(), member("mallory"), "missing")
	if err != nil || found {
		t.Fatalf("found = %t, error = %v; want not found without an error", found, err)
	}
}

func TestFindOperationReturnsReadFailures(t *testing.T) {
	t.Parallel()

	store := newInstanceStore()
	store.Data.ReadError = computetest.ErrWrite

	_, _, err := newOperations(store, operationsNow()).
		FindOperation(t.Context(), member("alice"), "operation-1")
	if !errors.Is(err, computetest.ErrWrite) {
		t.Fatalf("error = %v, want the read failure", err)
	}
}
