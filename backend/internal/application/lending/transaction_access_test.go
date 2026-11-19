package lending_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

var errConnectionHeld = errors.New("identity requested a connection while lending held it")

// connectionStore は単一接続の占有を再現する。実際に待機せず再入を即座に失敗させる。
type connectionStore struct {
	*lendingtest.Store

	held     bool
	attempts int
}

func (s *connectionStore) Transact(ctx context.Context, fn func(app.Transaction) error) error {
	s.held = true

	s.attempts++
	defer func() { s.held = false }()

	return s.Store.Transact(ctx, fn)
}

type connectionAccess struct {
	*lendingtest.Access

	store *connectionStore
}

func (a connectionAccess) GetMe(
	ctx context.Context,
	caller identity.Principal,
) (identity.MeView, error) {
	if a.store.held {
		return identity.MeView{}, errConnectionHeld
	}

	return a.Access.GetMe(ctx, caller)
}

func (a connectionAccess) ResolveBorrower(
	ctx context.Context,
	id string,
) (identity.BorrowerReference, error) {
	if a.store.held {
		return identity.BorrowerReference{}, errConnectionHeld
	}

	return a.Access.ResolveBorrower(ctx, id)
}

func (a connectionAccess) ActiveOrganizationIDs(
	ctx context.Context,
	id string,
	now time.Time,
) ([]string, error) {
	if a.store.held {
		return nil, errConnectionHeld
	}

	return a.Access.ActiveOrganizationIDs(ctx, id, now)
}

func guardConnection(env *fixture) *connectionStore {
	store := &connectionStore{Store: env.store, held: false, attempts: 0}
	access := connectionAccess{Access: env.access, store: store}
	env.service = app.NewService(store, access, env.clock, &lendingtest.IDs{}, nil)

	return store
}

func TestIdentityReadsReleaseConnectionBeforeLendingTransaction(t *testing.T) {
	t.Parallel()

	env := newFixture()
	guardConnection(&env)
	created := create(t, &env)

	view, err := env.service.GetMine(t.Context(), env.alice)
	if err != nil || view.ID != created.ID {
		t.Fatalf("get mine = %+v, %v", view, err)
	}
}

func TestRetryRefreshesOrganizationMembership(t *testing.T) {
	t.Parallel()

	for _, expired := range []bool{false, true} {
		t.Run(map[bool]string{false: "removed", true: "expired"}[expired], func(t *testing.T) {
			t.Parallel()

			env := newFixture()
			store := guardConnection(&env)
			env.command.BorrowerID = "lab"
			create(t, &env)
			env.access.Memberships["alice"] = []lendingtest.Membership{
				{OrganizationID: "lab", ValidUntil: env.clock.Time.Add(time.Hour)},
			}
			env.store.FailAt, env.store.Failure, env.store.FailuresLeft = "commit", domain.ErrVersionConflict, 1
			env.store.OnFailure = func() {
				if expired {
					env.clock.Time = env.clock.Time.Add(time.Hour)
				} else {
					delete(env.access.Memberships, "alice")
				}
			}
			_, err := env.service.GetMine(t.Context(), env.alice)
			assertCode(t, err, "lending.not_found")

			if store.attempts != 3 {
				t.Fatalf("transactions = %d, want creation + two reads", store.attempts)
			}
		})
	}
}

func TestRetryRefreshesBorrowerResolution(t *testing.T) {
	t.Parallel()

	env := newFixture()
	store := guardConnection(&env)
	env.command.BorrowerID = "lab"
	env.store.FailAt, env.store.Failure, env.store.FailuresLeft = "commit", domain.ErrVersionConflict, 1
	env.store.OnFailure = func() { delete(env.access.Borrowers, "lab") }
	_, err := env.service.Create(t.Context(), env.owner, env.command)
	assertCode(t, err, "borrower.not_found")

	if store.attempts != 1 || len(env.store.Lendings) != 0 {
		t.Fatal("borrower rejection must precede the retry transaction")
	}
}
