package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

func TestRequireLinkedUser(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		operationID string
		userID      string
		wantCalled  bool
	}{
		{"GetMe", "", false},
		{"ListTemplates", "", false},
		{"GetMe", "alice", true},
		{"AcceptInvitation", "", true},
		{"Logout", "", true},
	} {
		t.Run(testCase.operationID+"/"+testCase.userID, func(t *testing.T) {
			t.Parallel()

			called := false
			next := func(context.Context, http.ResponseWriter, *http.Request, any) (any, error) {
				called = true

				return struct{}{}, nil
			}

			ctx := appactor.WithPrincipal(
				t.Context(),
				appactor.Principal{UserID: testCase.userID, Role: ""},
			)
			request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)

			_, err := requireLinkedUser(
				next,
				testCase.operationID,
			)(
				ctx,
				httptest.NewRecorder(),
				request,
				nil,
			)
			if called != testCase.wantCalled {
				t.Fatalf("called = %t, want %t", called, testCase.wantCalled)
			}

			var problem *apperror.Error
			if !testCase.wantCalled &&
				(!errors.As(err, &problem) || problem.Kind != apperror.KindUnauthenticated) {
				t.Fatalf("error = %v, want auth.unauthenticated", err)
			}
		})
	}
}
