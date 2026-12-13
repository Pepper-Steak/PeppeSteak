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
