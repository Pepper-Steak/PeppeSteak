package identity_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity/identitytest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

var errCommit = errors.New("commit failed")

func TestOrganizationAcceptanceAtomicity(t *testing.T) {
	t.Parallel()

	const token = "organization-invitation-token-at-least-32"

	store := identitytest.NewStore()

	err := identitytest.SeedOrganizationInvitation(store, token, true, true, 1)
	if err != nil {
		t.Fatal(err)
	}

	deps := &identitytest.Dependencies{}
	service := app.NewManagementService(store, deps, deps, nil)
	ctx := app.WithVerifiedSession(
		t.Context(),
		app.VerifiedSession{
			Reference:   "session",
			UserID:      "",
			Issuer:      "https://issuer.example",
			Subject:     "subject",
			DisplayName: "Name",
		},
	)
	store.Failure = errCommit

	err = service.AcceptInvitation(ctx, token)
	if !errors.Is(err, errCommit) || len(store.Members) != 0 ||
		len(store.Users["invited"].ExternalIdentities()) != 0 ||
		store.Invitations[deps.Digest(token)].Consumed() {
		t.Fatal("partial commit")
	}

	store.Failure = nil

	var (
		success atomic.Int32
		gone    atomic.Int32
		group   sync.WaitGroup
	)
	for range 8 {
		group.Go(func() {
			acceptErr := service.AcceptInvitation(ctx, token)
			if acceptErr == nil {
				success.Add(1)

				return
			}

			problem, ok := apperror.As(acceptErr)
			if ok && problem.Kind == apperror.KindGone {
				gone.Add(1)
			}
		})
	}

	group.Wait()

	if success.Load() != 1 || gone.Load() != 7 || !store.Members[[2]string{"lab", "invited"}] {
		t.Fatalf("success=%d gone=%d members=%v", success.Load(), gone.Load(), store.Members)
	}

	owner := app.Principal{UserID: "owner", Role: "borrower"}
	link := store.Users["invited"].ExternalIdentities()[0]

	err = service.UnlinkExternalIdentity(t.Context(), owner, "invited", string(link.ID()))
	if err != nil || !store.Revoked["invited"] {
		t.Fatalf("unlink: %v", err)
	}

	err = service.Logout(ctx)
	if err != nil || !store.Revoked["session"] {
		t.Fatalf("logout: %v", err)
	}
}

func TestManagementAuthorizationAndRollback(t *testing.T) {
	t.Parallel()

	store := identitytest.NewStore()
	deps := &identitytest.Dependencies{}
	service := app.NewManagementService(store, deps, deps, nil)
	owner := app.Principal{UserID: "owner", Role: ""}
	store.Failure = errCommit

	_, _, err := service.CreateUser(t.Context(), owner, "Borrower")
	if !errors.Is(err, errCommit) || len(store.Users) != 1 || len(store.Invitations) != 0 {
		t.Fatal("partial creation")
	}

	store.Failure = nil

	user, invite, err := service.CreateUser(t.Context(), owner, "Borrower")
	if err != nil {
		t.Fatal(err)
	}

	if _, found := store.Invitations[invite.Token]; found {
		t.Fatal("plaintext token persisted")
	}

	_, err = service.ListUsers(t.Context(), app.Principal{UserID: user.ID, Role: "owner"})

	problem, ok := apperror.As(err)
	if !ok || problem.Code != "auth.owner_required" {
		t.Fatalf("authorization: %v", err)
	}

	store.Failure = domain.ErrVersionConflict
	_, err = service.InviteUser(t.Context(), owner, user.ID)

	problem, ok = apperror.As(err)
	if !ok || problem.Kind != apperror.KindConflict {
		t.Fatalf("retry exhaustion: %v", err)
	}
}
