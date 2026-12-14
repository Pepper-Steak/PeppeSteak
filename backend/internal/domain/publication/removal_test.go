package publication_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

func TestRequestRemovalPreservesObservations(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, active, requested string
		expected                error
	}{
		{name: "accepted", requested: "remove"},
		{name: "registration in progress", active: "register", requested: "remove", expected: publication.ErrEndpointBusy},
		{name: "removal in progress", active: "remove", requested: "other", expected: publication.ErrEndpointBusy},
		{name: "missing operation", expected: publication.ErrInvalidEndpoint},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			observed := publication.EndpointSnapshot{
				ID: "endpoint", PublicName: "demo", InstanceID: "vm", Port: 443,
				DNS: publication.Ready, Route: publication.Failed, TLS: publication.Pending,
				ObservedAt: time.Unix(1, 0), ActiveOperationID: testCase.active,
			}

			endpoint, err := publication.RestoreEndpoint(&observed)
			if err != nil {
				t.Fatal(err)
			}

			err = endpoint.RequestRemoval(testCase.requested)
			if !errors.Is(err, testCase.expected) {
				t.Fatalf("RequestRemoval: got %v, want %v", err, testCase.expected)
			}

			if testCase.expected == nil {
				observed.ActiveOperationID = testCase.requested
			}

			if endpoint.Snapshot() != observed {
				t.Fatalf("unexpected endpoint snapshot: %+v", endpoint.Snapshot())
			}
		})
	}
}

func TestRemovedNameStaysHeldUntilLendingEnds(t *testing.T) {
	t.Parallel()

	name, err := publication.RestorePublicName("demo", publication.InUse)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Unix(1, 0)

	claim, err := publication.RestoreNameClaim(name, "original", time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	quota := &publication.NameQuota{Limit: 1, Used: 1}

	err = claim.HoldAfterRemoval("other")
	if !errors.Is(err, publication.ErrPublicNameOccupied) ||
		claim.PublicName().Status() != publication.InUse {
		t.Fatalf("another lending changed the claim: %+v, %v", claim, err)
	}

	err = claim.HoldAfterRemoval("original")
	if err != nil || claim.PublicName().Status() != publication.Held ||
		claim.LendingID() != "original" {
		t.Fatalf("expected the original claim to remain held: %+v, %v", claim, err)
	}

	held := claim

	reserve, err := held.Register(
		mustPublicName(t, claim.PublicName().Name()),
		"original",
		quota,
		now,
	)
	if err != nil || reserve {
		t.Fatalf("reusing a held name must reuse its slot: reserve=%t error=%v", reserve, err)
	}

	until := now.Add(time.Hour)

	err = claim.StartCooling("original", until)
	if err != nil || claim.PublicName().Status() != publication.Cooling ||
		!claim.CoolingUntil().Equal(until) {
		t.Fatalf("expected a cooling claim: %+v, %v", claim, err)
	}

	err = claim.HoldAfterRemoval("original")
	if !errors.Is(err, publication.ErrPublicNameOccupied) ||
		claim.PublicName().Status() != publication.Cooling {
		t.Fatalf("late completion changed the cooling claim: %+v, %v", claim, err)
	}

	_, err = claim.Register(mustPublicName(t, claim.PublicName().Name()), "other", quota, now)
	if !errors.Is(err, publication.ErrPublicNameOccupied) {
		t.Fatalf("expected the cooling name to stay unavailable: %v", err)
	}
}
