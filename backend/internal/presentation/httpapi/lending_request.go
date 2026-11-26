package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

func writeJSONValidationError(
	w http.ResponseWriter,
	r *http.Request,
	logger *slog.Logger,
	err error,
) {
	_, isApplicationError := apperror.As(err)
	if isApplicationError {
		handleResponseError(logger)(w, r, err)

		return
	}

	handleRequestError(logger)(w, r, err)
}

func validateRequestJSON(r *http.Request, contents []byte) error {
	err := validateSingleJSONValue(contents)
	if err != nil {
		return err
	}

	if r.Method == http.MethodPost && r.URL.Path == "/api/v1/admin/lendings" {
		return validateLendingFields(contents)
	}

	return nil
}

// validateLendingFields checks required JSON fields before the generated decoder turns
// absent/null numbers into zero. In particular, publicNameCount=0 is a valid explicit value.
func validateLendingFields(contents []byte) error {
	var fields map[string]json.RawMessage

	err := json.Unmarshal(contents, &fields)
	if err != nil {
		return fmt.Errorf("decode lending fields: %w", err)
	}

	err = requireFields(fields, "", []string{"borrower", "expiresAt", "limits"})
	if err != nil {
		return err
	}

	err = requireObjectFields(fields["borrower"], "borrower.", []string{"kind", "id"})
	if err != nil {
		return err
	}

	return requireObjectFields(
		fields["limits"],
		"limits.",
		[]string{"cpuCores", "memoryMiB", "storageGiB", "instanceCount", "publicNameCount"},
	)
}

func requireObjectFields(contents json.RawMessage, prefix string, names []string) error {
	var fields map[string]json.RawMessage

	err := json.Unmarshal(contents, &fields)
	if err != nil {
		return fmt.Errorf("decode lending %sfields: %w", prefix, err)
	}

	return requireFields(fields, prefix, names)
}

func requireFields(fields map[string]json.RawMessage, prefix string, names []string) error {
	for _, name := range names {
		value, exists := fields[name]
		if !exists || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return apperror.Invalid(
				prefix+name,
				"request.required_field",
				"field is required and cannot be null",
			)
		}
	}

	return nil
}
