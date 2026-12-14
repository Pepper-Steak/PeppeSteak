package identity_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity/identitytest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

var errManagementCommit = errors.New("commit failed")

func managementFixture(
	t *testing.T,
) (*app.ManagementService, *identitytest.Store, appactor.Principal) {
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
	), store, appactor.Principal{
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

	caller := appactor.Principal{UserID: user.ID, Role: "owner"}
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

// managementAuditRecorder は ManagementService が記録した監査イベントを保持する。
type managementAuditRecorder struct {
	events []appaudit.Event
}

func (recorder *managementAuditRecorder) Record(_ context.Context, event *appaudit.Event) {
	recorder.events = append(recorder.events, *event)
}

func TestManagementAuditResultFollowsErrorKind(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		setup    func(store *identitytest.Store)
		callerID string
		userID   string
		want     outcome.Result
		reason   string
	}{
		{"success", func(*identitytest.Store) {}, "owner", "owner", outcome.Success(), ""},
		{
			"not found is rejected",
			func(*identitytest.Store) {},
			"owner",
			"missing",
			outcome.Rejected(),
			"user.not_found",
		},
		{
			"non-owner is denied",
			func(*identitytest.Store) {},
			"borrower",
			"owner",
			outcome.Denied(),
			"auth.owner_required",
		},
		{
			"unauthenticated is denied",
			func(*identitytest.Store) {},
			"",
			"owner",
			outcome.Denied(),
			"auth.unauthenticated",
		},
		{
			"unexpected failure is error",
			func(store *identitytest.Store) { store.Failure = errManagementCommit },
			"owner",
			"owner",
			outcome.Error(),
			"identity.failed",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			store := identitytest.NewStore()

			owner, err := domain.NewUser("owner", "Owner", domain.RoleOwner)
			if err != nil {
				t.Fatal(err)
			}

			borrower, err := domain.NewUser("borrower", "Borrower", domain.RoleBorrower)
			if err != nil {
				t.Fatal(err)
			}

			store.Users[owner.ID()] = owner
			store.Users[borrower.ID()] = borrower
			test.setup(store)

			recorder := &managementAuditRecorder{}
			deps := &identitytest.Dependencies{}
			service := app.NewManagementService(store, deps, deps, recorder)
			caller := appactor.Principal{UserID: test.callerID, Role: ""}

			_, _ = service.InviteUser(t.Context(), caller, test.userID)

			if len(recorder.events) != 1 {
				t.Fatalf("audit events = %d, want 1", len(recorder.events))
			}

			event := recorder.events[0]
			if event.Result != test.want || event.Reason != test.reason {
				t.Fatalf(
					"audit result = %v reason = %q, want %v reason = %q",
					event.Result,
					event.Reason,
					test.want,
					test.reason,
				)
			}
		})
	}
}

func TestManagementAuditIdentifiesTargetsFoundInTransaction(t *testing.T) {
	t.Parallel()

	store := identitytest.NewStore()

	owner, err := domain.NewUser("owner", "Owner", domain.RoleOwner)
	if err != nil {
		t.Fatal(err)
	}

	store.Users[owner.ID()] = owner
	recorder := &managementAuditRecorder{}
	deps := &identitytest.Dependencies{}
	service := app.NewManagementService(store, deps, deps, recorder)

	user, invitation, err := service.CreateUser(
		t.Context(),
		appactor.Principal{UserID: "owner", Role: ""},
		"Borrower",
	)
	if err != nil {
		t.Fatal(err)
	}

	var invitationID string

	for _, stored := range store.Invitations {
		invitationID = string(stored.ID())
	}

	// 初めての受け入れでは、セッションにまだ利用者がない。
	ctx := app.WithAuthenticatedSession(t.Context(), app.AuthenticatedSession{
		Reference: "session", UserID: "", Issuer: "https://issuer.example",
		Subject: "subject", DisplayName: "Name",
	})

	err = service.AcceptInvitation(ctx, invitation.Token)
	if err != nil {
		t.Fatal(err)
	}

	got := make([]string, 0, len(recorder.events))
	for index := range recorder.events {
		event := &recorder.events[index]
		got = append(got, event.Action+" "+event.ActorID+" "+event.Target)
	}

	want := []string{
		"user.create owner " + user.ID,
		"invitation.accept " + user.ID + " " + invitationID,
	}
	if invitationID == "" || len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("audit = %q, want %q", got, want)
	}
}

// 受け入れに失敗した試行は、トークンの招待先の利用者の操作として監査に残さない。
func TestFailedInvitationAcceptanceKeepsTheCallerEmpty(t *testing.T) {
	t.Parallel()

	store := identitytest.NewStore()

	owner, err := domain.NewUser("owner", "Owner", domain.RoleOwner)
	if err != nil {
		t.Fatal(err)
	}

	store.Users[owner.ID()] = owner
	recorder := &managementAuditRecorder{}
	deps := &identitytest.Dependencies{}
	service := app.NewManagementService(store, deps, deps, recorder)

	_, invitation, err := service.CreateUser(
		t.Context(),
		appactor.Principal{UserID: "owner", Role: ""},
		"Borrower",
	)
	if err != nil {
		t.Fatal(err)
	}

	session := func(subject string) context.Context {
		return app.WithAuthenticatedSession(t.Context(), app.AuthenticatedSession{
			Reference: subject, UserID: "", Issuer: "https://issuer.example",
			Subject: subject, DisplayName: "Name",
		})
	}

	err = service.AcceptInvitation(session("invited"), invitation.Token)
	if err != nil {
		t.Fatal(err)
	}

	// 使われた招待のトークンを、別の人が利用者のないセッションで送る。
	err = service.AcceptInvitation(session("someone-else"), invitation.Token)
	if err == nil {
		t.Fatal("a consumed invitation was accepted again")
	}

	last := recorder.events[len(recorder.events)-1]
	if last.Action != "invitation.accept" || last.ActorID != "" ||
		last.Result.String() == "success" {
		t.Fatalf("audit of the failed acceptance = %+v, want an empty caller", last)
	}
}

func TestOrganizationAcceptanceAtomicity(t *testing.T) {
	t.Parallel()

	const token = "organization-invitation-token-at-least-32"

	store := identitytest.NewStore()

	err := identitytest.SeedOrganizationInvitation(store, token, identitytest.OrganizationState{
		Approved: true, InvitationBased: true, Administrators: 1,
	})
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
	if !errors.Is(err, errManagementCommit) || store.IsMember("lab", "invited") ||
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

	if successes.Load() != 1 || gone.Load() != 7 || !store.IsMember("lab", "invited") {
		t.Fatalf(
			"success=%d gone=%d member=%v",
			successes.Load(),
			gone.Load(),
			store.IsMember("lab", "invited"),
		)
	}

	link := store.Users["invited"].ExternalIdentities()[0]

	owner := appactor.Principal{UserID: "owner", Role: "borrower"}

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
	owner := appactor.Principal{UserID: "owner"}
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

	_, err = service.ListUsers(t.Context(), appactor.Principal{UserID: user.ID, Role: "owner"})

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
