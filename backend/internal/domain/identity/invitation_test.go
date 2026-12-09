package identity_test

import (
	"errors"
	"testing"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

func TestInvitationConsumption(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)

	invitation, err := domain.NewInvitation("invite", "user", "lab", "digest", now)
	if err != nil {
		t.Fatal(err)
	}

	_, err = invitation.Consume(now.Add(72 * time.Hour))
	if !errors.Is(err, domain.ErrInvitationGone) {
		t.Fatalf("expiry: %v", err)
	}

	_, err = invitation.Consume(now.Add(73 * time.Hour))
	if !errors.Is(err, domain.ErrInvitationGone) {
		t.Fatalf("after expiry: %v", err)
	}

	used, err := invitation.Consume(now.Add(72*time.Hour - time.Nanosecond))
	if err != nil {
		t.Fatal(err)
	}

	_, err = used.Consume(now)
	if !errors.Is(err, domain.ErrInvitationGone) {
		t.Fatalf("reuse: %v", err)
	}

	if invitation.Consumed() || invitation.OrganizationID() != "lab" ||
		invitation.UserID() != "user" {
		t.Fatal("invitation mutated")
	}

	_, err = invitation.Consume(now)
	if err != nil {
		t.Fatalf("original invitation mutated: %v", err)
	}
}
