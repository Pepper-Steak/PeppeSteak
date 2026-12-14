package identity_test

import (
	"testing"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
)

func TestProfileIsLender(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name            string
		profile         app.MeView
		caller          appactor.Principal
		want            bool
		wantUnauthorize bool
	}{
		{
			name:    "owner",
			profile: app.MeView{ID: "owner", Role: "owner"},
			caller:  appactor.Principal{UserID: "owner", Role: "owner"},
			want:    true,
		},
		{
			name:    "session role is not trusted",
			profile: app.MeView{ID: "alice", Role: "borrower"},
			caller:  appactor.Principal{UserID: "alice", Role: "owner"},
			want:    false,
		},
		{
			name:            "another user's profile",
			profile:         app.MeView{ID: "owner", Role: "owner"},
			caller:          appactor.Principal{UserID: "alice", Role: "owner"},
			wantUnauthorize: true,
		},
		{
			name:            "anonymous",
			profile:         app.MeView{ID: "", Role: "owner"},
			caller:          appactor.Principal{UserID: "", Role: ""},
			wantUnauthorize: true,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := app.ProfileIsLender(&testCase.profile, testCase.caller)

			problem, isProblem := apperror.As(err)
			unauthorized := isProblem && problem.Kind == apperror.KindUnauthenticated

			if unauthorized != testCase.wantUnauthorize || got != testCase.want ||
				(!testCase.wantUnauthorize && err != nil) {
				t.Fatalf("ProfileIsLender() = %v, %v; want %v, unauthenticated=%v",
					got, err, testCase.want, testCase.wantUnauthorize)
			}
		})
	}
}
