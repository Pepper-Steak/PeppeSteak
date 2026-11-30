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

func TestOrganizationAdmission(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		approved, based bool
		admins          int
		allowed         bool
	}{{true, true, 1, true}, {false, true, 1, false}, {true, false, 1, false}, {true, true, 0, false}} {
		policy := domain.NewOrganizationAdmission(test.approved, test.based, test.admins)
		if (policy.CheckInvitation() == nil) != test.allowed {
			t.Fatalf("policy: %+v", test)
		}
	}
}

func TestExternalIdentityLinkOwnership(t *testing.T) {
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
	if err != nil || len(user.ExternalIdentities()) != 0 ||
		len(copyUser.ExternalIdentities()) != 1 {
		t.Fatal("unlink mutated copied aggregate")
	}
}
