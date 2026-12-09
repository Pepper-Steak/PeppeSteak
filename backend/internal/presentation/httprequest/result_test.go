package httprequest_test

import (
	"net/http"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httprequest"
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
		{http.StatusRequestEntityTooLarge, outcome.Rejected()},
		{http.StatusUnprocessableEntity, outcome.Rejected()},
		{http.StatusInternalServerError, outcome.Error()},
		{http.StatusNotImplemented, outcome.Error()},
		{http.StatusServiceUnavailable, outcome.Error()},
	}

	for _, test := range tests {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			t.Parallel()

			if got := httprequest.ResultFromStatus(test.status); got != test.want {
				t.Fatalf("ResultFromStatus(%d) = %v, want %v", test.status, got, test.want)
			}
		})
	}
}
