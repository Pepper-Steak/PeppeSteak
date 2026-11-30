package identity_test

import (
	"errors"
	"testing"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

func TestInvitationExpiryAndConsumption(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)

	invitation, err := domain.NewInvitation("invitation", "user", "digest", now)
	if err != nil {
		t.Fatal(err)
	}

	for _, offset := range []time.Duration{72 * time.Hour, 73 * time.Hour} {
		_, err = invitation.Consume(now.Add(offset))
		if !errors.Is(err, domain.ErrInvitationGone) {
			t.Fatalf("expiry: %v", err)
		}
	}

	used, err := invitation.Consume(now.Add(72*time.Hour - time.Nanosecond))
	if err != nil {
		t.Fatal(err)
	}

	_, err = used.Consume(now)
	if !errors.Is(err, domain.ErrInvitationGone) {
		t.Fatalf("reuse: %v", err)
	}

	_, err = invitation.Consume(now)
	if err != nil {
		t.Fatalf("original mutated: %v", err)
	}
}

func TestExternalIdentityOwnership(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser("user", "User", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	link, err := domain.NewExternalIdentity(
		"link",
		"https://issuer.example",
		"subject",
		"Name",
		time.Now(),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = user.LinkExternalIdentity(link)
	if err != nil {
		t.Fatal(err)
	}

	copyUser := user

	err = user.LinkExternalIdentity(link)
	if !errors.Is(err, domain.ErrExternalIdentityConflict) {
		t.Fatalf("duplicate: %v", err)
	}

	err = user.UnlinkExternalIdentity("other")
	if !errors.Is(err, domain.ErrExternalIdentityNotFound) {
		t.Fatalf("ownership: %v", err)
	}

	err = user.UnlinkExternalIdentity("link")
	if err != nil {
		t.Fatal(err)
	}

	if len(copyUser.ExternalIdentities()) != 1 || len(user.ExternalIdentities()) != 0 {
		t.Fatal("aggregate alias")
	}
}
