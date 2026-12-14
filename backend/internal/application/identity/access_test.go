package identity_test

import (
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity/identitytest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

func accessFixture(t *testing.T, approved bool) *app.Access {
	t.Helper()

	organizations := identitytest.NewStore()

	err := identitytest.SeedOrganizationInvitation(
		organizations,
		"access-test-token-with-at-least-32-chars",
		identitytest.OrganizationState{
			Approved:        approved,
			InvitationBased: true,
			Administrators:  1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	users := newMemoryRepository()
	for _, user := range []domain.User{
		domain.RestoreUser("owner", "Owner", domain.RoleOwner, nil, 1),
		domain.RestoreUser("founder", "Founder", domain.RoleBorrower, nil, 1),
		domain.RestoreUser("alice", "Alice", domain.RoleBorrower, nil, 1),
	} {
		err = users.Add(t.Context(), user)
		if err != nil {
			t.Fatal(err)
		}
	}

	return app.NewAccess(users, organizations)
}

func TestAccessIsLenderReadsStoredRole(t *testing.T) {
	t.Parallel()

	access := accessFixture(t, true)

	for _, testCase := range []struct {
		name   string
		caller appactor.Principal
		lender bool
		denied bool
	}{
		// セッションの役割は信用しない。
		{name: "owner", caller: appactor.Principal{UserID: "owner", Role: "borrower"}, lender: true},
		{name: "borrower", caller: appactor.Principal{UserID: "alice", Role: "owner"}},
		{
			name:   "missing user",
			caller: appactor.Principal{UserID: "gone", Role: "owner"},
			denied: true,
		},
		{
			name:   "no user",
			caller: appactor.Principal{UserID: "", Role: "owner"},
			denied: true,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			lender, err := access.IsLender(t.Context(), testCase.caller)
			if testCase.denied {
				requireKind(t, err, apperror.KindUnauthenticated, "auth.unauthenticated")

				return
			}

			if err != nil || lender != testCase.lender {
				t.Fatalf("IsLender = %v, %v; want %v", lender, err, testCase.lender)
			}
		})
	}
}

func TestAccessVerifyBorrower(t *testing.T) {
	t.Parallel()

	approved, pending := accessFixture(t, true), accessFixture(t, false)

	for _, testCase := range []struct {
		name     string
		access   *app.Access
		borrower appactor.BorrowerReference
		found    bool
	}{
		{name: "user", access: approved, borrower: appactor.BorrowerReference{UserID: "alice"}, found: true},
		{name: "missing user", access: approved, borrower: appactor.BorrowerReference{UserID: "gone"}},
		{
			name: "approved organization", access: approved,
			borrower: appactor.BorrowerReference{OrganizationID: "lab"}, found: true,
		},
		{name: "pending organization", access: pending, borrower: appactor.BorrowerReference{OrganizationID: "lab"}},
		{name: "missing organization", access: approved, borrower: appactor.BorrowerReference{OrganizationID: "x"}},
		{
			name: "both", access: approved,
			borrower: appactor.BorrowerReference{UserID: "alice", OrganizationID: "lab"},
		},
		{name: "neither", access: approved, borrower: appactor.BorrowerReference{}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := testCase.access.VerifyBorrower(t.Context(), testCase.borrower)
			if testCase.found {
				if err != nil {
					t.Fatal(err)
				}

				return
			}

			requireCode(t, err, apperror.CodeBorrowerNotFound)
		})
	}
}

func TestAccessActingBorrower(t *testing.T) {
	t.Parallel()

	approved, pending := accessFixture(t, true), accessFixture(t, false)
	now := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)

	for _, testCase := range []struct {
		name             string
		access           *app.Access
		user, borrower   string
		want             appactor.BorrowerReference
		wantNotFoundCode bool
	}{
		{name: "self", access: approved, user: "alice", borrower: "alice", want: appactor.BorrowerReference{UserID: "alice"}},
		{
			name: "member of approved organization", access: approved, user: "founder", borrower: "lab",
			want: appactor.BorrowerReference{OrganizationID: "lab"},
		},
		{name: "not a member", access: approved, user: "alice", borrower: "lab", wantNotFoundCode: true},
		{name: "member of pending organization", access: pending, user: "founder", borrower: "lab", wantNotFoundCode: true},
		{name: "another user", access: approved, user: "alice", borrower: "founder", wantNotFoundCode: true},
		{name: "no user", access: approved, user: "", borrower: "lab", wantNotFoundCode: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := testCase.access.ActingBorrower(
				t.Context(),
				testCase.user,
				testCase.borrower,
				now,
			)
			if testCase.wantNotFoundCode {
				requireCode(t, err, apperror.CodeBorrowerNotFound)

				return
			}

			if err != nil || got != testCase.want {
				t.Fatalf("ActingBorrower = %+v, %v; want %+v", got, err, testCase.want)
			}
		})
	}
}
