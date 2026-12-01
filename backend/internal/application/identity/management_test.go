package identity_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity/identitytest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

var errManagementCommit = errors.New("commit failed")

func managementFixture(t *testing.T) (*app.ManagementService, *identitytest.Store, app.Principal) {
	t.Helper()

	store := identitytest.NewStore()

	owner, err := domain.NewUser("owner", "Owner", domain.RoleOwner)
	if err != nil {
		t.Fatal(err)
	}

	store.Users[owner.ID()] = owner
	deps := &identitytest.Dependencies{}

	return app.NewManagementService(
		store,
		deps,
		deps,
		nil,
	), store, app.Principal{
		UserID: "owner",
		Role:   "borrower",
	}
}

func TestManagementInvitationAtomicity(t *testing.T) {
	t.Parallel()
	service, store, owner := managementFixture(t)

	user, inv, err := service.CreateUser(t.Context(), owner, "Borrower")
	if err != nil {
		t.Fatal(err)
	}

	session := app.AuthenticatedSession{
		Reference:   "session",
		UserID:      "",
		Issuer:      "https://issuer.example",
		Subject:     "subject",
		DisplayName: "Name",
	}
	ctx := app.WithAuthenticatedSession(t.Context(), session)
	store.Failure = errManagementCommit

	err = service.AcceptInvitation(ctx, inv.Token)
	if err == nil || len(store.Users[domain.UserID(user.ID)].ExternalIdentities()) != 0 {
		t.Fatal("failed commit persisted a link")
	}

	store.Failure = nil

	var (
		successes atomic.Int32
		gone      atomic.Int32
		group     sync.WaitGroup
	)
	for range 8 {
		group.Go(func() {
			acceptErr := service.AcceptInvitation(ctx, inv.Token)
			if acceptErr == nil {
				successes.Add(1)

				return
			}

			problem, ok := apperror.As(acceptErr)
			if ok && problem.Kind == apperror.KindGone {
				gone.Add(1)
			}
		})
	}

	group.Wait()

	if successes.Load() != 1 || gone.Load() != 7 {
		t.Fatalf("success=%d gone=%d", successes.Load(), gone.Load())
	}

	other, otherInvite, err := service.CreateUser(t.Context(), owner, "Other")
	if err != nil {
		t.Fatal(err)
	}

	err = service.AcceptInvitation(ctx, otherInvite.Token)

	problem, ok := apperror.As(err)
	if !ok || problem.Kind != apperror.KindConflict {
		t.Fatalf("global uniqueness: %v", err)
	}

	if len(store.Users[domain.UserID(other.ID)].ExternalIdentities()) != 0 {
		t.Fatal("duplicate link persisted")
	}

	link := store.Users[domain.UserID(user.ID)].ExternalIdentities()[0]
	store.Failure = errManagementCommit

	err = service.UnlinkExternalIdentity(t.Context(), owner, user.ID, string(link.ID()))
	if err == nil || len(store.Users[domain.UserID(user.ID)].ExternalIdentities()) != 1 {
		t.Fatal("unlink rollback failed")
	}

	store.Failure = nil

	err = service.UnlinkExternalIdentity(t.Context(), owner, user.ID, string(link.ID()))
	if err != nil || !store.Revoked[user.ID] {
		t.Fatalf("unlink/revoke: %v", err)
	}

	err = service.Logout(ctx)
	if err != nil || !store.Revoked[session.Reference] {
		t.Fatalf("logout: %v", err)
	}
}

func TestManagementAuthorization(t *testing.T) {
	t.Parallel()
	service, store, owner := managementFixture(t)

	user, _, err := service.CreateUser(t.Context(), owner, "Borrower")
	if err != nil {
		t.Fatal(err)
	}

	caller := app.Principal{UserID: user.ID, Role: "owner"}
	_, err = service.ListUsers(t.Context(), caller)

	problem, ok := apperror.As(err)
	if !ok || problem.Kind != apperror.KindForbidden {
		t.Fatalf("spoofed role: %v", err)
	}

	_, _, err = service.CreateUser(t.Context(), owner, " ")

	problem, ok = apperror.As(err)
	if !ok || problem.Kind != apperror.KindInvalid {
		t.Fatalf("name: %v", err)
	}

	delete(store.Users, "owner")

	_, err = service.InviteUser(t.Context(), owner, user.ID)

	problem, ok = apperror.As(err)
	if !ok || problem.Kind != apperror.KindUnauthenticated {
		t.Fatalf("deleted caller: %v", err)
	}
}

func TestExpiredInvitationAndFailedCreation(t *testing.T) {
	t.Parallel()
	service, store, owner := managementFixture(t)
	store.Failure = errManagementCommit

	_, _, err := service.CreateUser(t.Context(), owner, "Borrower")
	if err == nil || len(store.Users) != 1 || len(store.Invitations) != 0 {
		t.Fatal("partial creation")
	}

	store.Failure = nil

	user, invite, err := service.CreateUser(t.Context(), owner, "Borrower")
	if err != nil {
		t.Fatal(err)
	}

	deps := &identitytest.Dependencies{}

	expired, err := domain.NewInvitation(
		"expired",
		domain.UserID(user.ID),
		domain.OrganizationID(""),
		deps.Digest(invite.Token),
		deps.Now().Add(-72*time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	store.Invitations[expired.Digest()] = expired
	ctx := app.WithAuthenticatedSession(
		t.Context(),
		app.AuthenticatedSession{
			Reference:   "verified",
			UserID:      "",
			Issuer:      "https://issuer.example",
			Subject:     "subject",
			DisplayName: "Name",
		},
	)
	err = service.AcceptInvitation(ctx, invite.Token)

	problem, ok := apperror.As(err)
	if !ok || problem.Kind != apperror.KindGone {
		t.Fatalf("expired invitation: %v", err)
	}

	if len(store.Users[domain.UserID(user.ID)].ExternalIdentities()) != 0 {
		t.Fatal("expired token linked identity")
	}
}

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
	ctx := app.WithAuthenticatedSession(
		t.Context(),
		app.AuthenticatedSession{
			Reference:   "session",
			Issuer:      "https://issuer.example",
			Subject:     "subject",
			DisplayName: "Name",
		},
	)
	store.Failure = errManagementCommit

	err = service.AcceptInvitation(ctx, token)
	if !errors.Is(err, errManagementCommit) || len(store.Members) != 0 ||
		len(store.Users["invited"].ExternalIdentities()) != 0 ||
		store.Invitations[deps.Digest(token)].Consumed() {
		t.Fatal("partial organization acceptance persisted")
	}

	store.Failure = nil

	var (
		successes atomic.Int32
		gone      atomic.Int32
		group     sync.WaitGroup
	)
	for range 8 {
		group.Go(func() {
			acceptErr := service.AcceptInvitation(ctx, token)
			if acceptErr == nil {
				successes.Add(1)

				return
			}

			problem, ok := apperror.As(acceptErr)
			if ok && problem.Kind == apperror.KindGone {
				gone.Add(1)
			}
		})
	}

	group.Wait()

	if successes.Load() != 1 || gone.Load() != 7 || !store.Members[[2]string{"lab", "invited"}] {
		t.Fatalf("success=%d gone=%d members=%v", successes.Load(), gone.Load(), store.Members)
	}

	link := store.Users["invited"].ExternalIdentities()[0]

	owner := app.Principal{UserID: "owner", Role: "borrower"}

	err = service.UnlinkExternalIdentity(
		t.Context(),
		owner,
		"invited",
		string(link.ID()),
	)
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
	owner := app.Principal{UserID: "owner"}
	store.Failure = errManagementCommit

	_, _, err := service.CreateUser(t.Context(), owner, "Borrower")
	if !errors.Is(err, errManagementCommit) || len(store.Users) != 1 ||
		len(store.Invitations) != 0 {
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
