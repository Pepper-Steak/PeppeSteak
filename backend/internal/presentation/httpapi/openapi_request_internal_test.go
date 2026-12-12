package httpapi

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

func TestRequestBodyValidatorMatchesAbsoluteFormByPath(t *testing.T) {
	t.Parallel()

	validator, err := newRequestBodyValidator()
	if err != nil {
		t.Fatal(err)
	}

	body := `{"capacity":{"cpuCores":1}}`

	request, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodPatch,
		"http://example.com/api/v1/admin/compute-hosts/host-1",
		strings.NewReader(body),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = validator.validate(request, []byte(body))
	if err == nil {
		t.Fatal("absolute-form request skipped required-field validation")
	}

	problem, ok := apperror.As(err)
	if !ok || problem.Code != requiredFieldCode || problem.Field != "capacity.memoryMiB" {
		t.Fatalf("validation error = %#v, want request.required_field for capacity.memoryMiB", err)
	}
}
