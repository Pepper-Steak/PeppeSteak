package httpapi

import (
	"net/http"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

func TestResultFromStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status int
		want   outcome.Result
	}{
		{http.StatusOK, outcome.Success()},
		{http.StatusAccepted, outcome.Success()},
		{http.StatusNoContent, outcome.Success()},
		{http.StatusFound, outcome.Success()},
		{http.StatusBadRequest, outcome.Rejected()},
		{http.StatusUnauthorized, outcome.Denied()},
		{http.StatusForbidden, outcome.Denied()},
		{http.StatusNotFound, outcome.Rejected()},
		{http.StatusMethodNotAllowed, outcome.Rejected()},
		{http.StatusConflict, outcome.Rejected()},
		{http.StatusGone, outcome.Rejected()},
		{http.StatusUnprocessableEntity, outcome.Rejected()},
		{http.StatusInternalServerError, outcome.Error()},
		{http.StatusNotImplemented, outcome.Error()},
		{http.StatusServiceUnavailable, outcome.Error()},
	}

	for _, test := range tests {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			t.Parallel()

			if got := resultFromStatus(test.status); got != test.want {
				t.Fatalf("resultFromStatus(%d) = %v, want %v", test.status, got, test.want)
			}
		})
	}
}

// すべての Kind で、Kind から status を経由した result と Kind から直接決めた result が一致する。
func TestResultFromStatusMatchesResultFromKind(t *testing.T) {
	t.Parallel()

	kinds := []apperror.Kind{
		apperror.KindInvalid,
		apperror.KindUnauthenticated,
		apperror.KindForbidden,
		apperror.KindNotFound,
		apperror.KindConflict,
		apperror.KindUnavailable,
		apperror.KindGone,
	}

	for _, kind := range kinds {
		status, ok := statusByKind[kind]
		if !ok {
			t.Fatalf("statusByKind has no entry for kind %d", kind)
		}

		if got, want := resultFromStatus(status), outcome.FromKind(kind); got != want {
			t.Fatalf("kind %d: resultFromStatus(%d) = %v, want %v", kind, status, got, want)
		}
	}
}
