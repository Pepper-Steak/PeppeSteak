package authorization_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/authorization"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
)

var errLookup = errors.New("lookup failed")

type lenders struct {
	lender bool
	err    error
}

func (l lenders) IsLender(context.Context, actor.Principal) (bool, error) {
	return l.lender, l.err
}

type recorder struct{ events []audit.Event }

func (r *recorder) Record(_ context.Context, event *audit.Event) {
	r.events = append(r.events, *event)
}

func TestRequireLender(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name       string
		lenders    lenders
		wantKind   apperror.Kind
		wantErr    error
		wantDenial bool
	}{
		{name: "lender", lenders: lenders{lender: true, err: nil}},
		{
			name:       "borrower",
			lenders:    lenders{lender: false, err: nil},
			wantKind:   apperror.KindForbidden,
			wantDenial: true,
		},
		{
			name:    "lookup failure",
			lenders: lenders{lender: false, err: errLookup},
			wantErr: errLookup,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			logger := &recorder{}
			now := clock.Func(func() time.Time { return time.Unix(100, 0).UTC() })

			err := authorization.RequireLender(
				t.Context(), testCase.lenders, now, logger,
				actor.Principal{UserID: "alice", Role: "borrower"}, "instance",
			)

			switch {
			case testCase.wantErr != nil:
				if !errors.Is(err, testCase.wantErr) {
					t.Fatalf("RequireLender() error = %v, want %v", err, testCase.wantErr)
				}
			case testCase.wantKind != 0:
				problem, ok := apperror.As(err)
				if !ok || problem.Kind != testCase.wantKind ||
					problem.Code != apperror.CodeAuthOwnerRequired {
					t.Fatalf("RequireLender() error = %v, want owner_required", err)
				}
			default:
				if err != nil {
					t.Fatalf("RequireLender() error = %v, want nil", err)
				}
			}

			denied := len(logger.events) == 1 &&
				logger.events[0].Action == "authorization.denied" &&
				logger.events[0].Target == "instance"
			if denied != testCase.wantDenial || (!testCase.wantDenial && len(logger.events) != 0) {
				t.Fatalf("audit events = %+v, want denial=%v", logger.events, testCase.wantDenial)
			}
		})
	}
}

type borrowers struct {
	ref actor.BorrowerReference
	err error
}

func (b borrowers) ActingBorrower(
	context.Context,
	string,
	string,
	time.Time,
) (actor.BorrowerReference, error) {
	return b.ref, b.err
}

func TestActingBorrower(t *testing.T) {
	t.Parallel()

	user := actor.BorrowerReference{UserID: "alice", OrganizationID: ""}
	team := actor.BorrowerReference{UserID: "", OrganizationID: "team"}

	for _, testCase := range []struct {
		name       string
		borrowerID string
		borrowers  borrowers
		want       actor.BorrowerReference
		wantErr    error
		wantCode   string
	}{
		{name: "self", borrowerID: "alice", borrowers: borrowers{ref: user}, want: user},
		{name: "organization", borrowerID: "team", borrowers: borrowers{ref: team}, want: team},
		{name: "empty id", borrowerID: "", borrowers: borrowers{ref: user}, wantCode: "x.not_found"},
		{
			name:       "not found is renamed",
			borrowerID: "team",
			borrowers:  borrowers{err: apperror.NotFound("borrower.not_found")},
			wantCode:   "x.not_found",
		},
		{
			name:       "mismatched reference",
			borrowerID: "team",
			borrowers:  borrowers{ref: actor.BorrowerReference{OrganizationID: "other"}},
			wantCode:   "x.not_found",
		},
		{
			name:       "another user",
			borrowerID: "bob",
			borrowers:  borrowers{ref: actor.BorrowerReference{UserID: "bob"}},
			wantCode:   "x.not_found",
		},
		{
			name:       "both kinds set",
			borrowerID: "team",
			borrowers:  borrowers{ref: actor.BorrowerReference{UserID: "alice", OrganizationID: "team"}},
			wantCode:   "x.not_found",
		},
		{
			name:       "lookup failure",
			borrowerID: "team",
			borrowers:  borrowers{err: errLookup},
			wantErr:    errLookup,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := authorization.ActingBorrower(
				t.Context(), testCase.borrowers, "alice", testCase.borrowerID,
				time.Unix(100, 0), "x.not_found",
			)

			switch {
			case testCase.wantErr != nil:
				if !errors.Is(err, testCase.wantErr) {
					t.Fatalf("ActingBorrower() error = %v, want %v", err, testCase.wantErr)
				}
			case testCase.wantCode != "":
				problem, ok := apperror.As(err)
				if !ok || problem.Kind != apperror.KindNotFound ||
					problem.Code != testCase.wantCode {
					t.Fatalf("ActingBorrower() error = %v, want 404 %s", err, testCase.wantCode)
				}
			default:
				if err != nil || got != testCase.want {
					t.Fatalf("ActingBorrower() = %+v, %v; want %+v", got, err, testCase.want)
				}
			}
		})
	}
}
