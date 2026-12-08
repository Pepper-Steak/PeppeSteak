package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

const minimumInvitationTokenRunes = 32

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

	if r.Method == http.MethodPost && r.URL.Path == "/api/v1/invitations/accept" {
		return validateAcceptInvitationFields(contents)
	}

	borrowerPath, underBorrowers := strings.CutPrefix(r.URL.Path, "/api/v1/borrowers/")
	if r.Method == http.MethodPost && underBorrowers {
		_, resource, _ := strings.Cut(borrowerPath, "/")
		if resource == "instances" {
			return validateCreateInstanceFields(contents)
		}
	}

	id, instancePath := strings.CutPrefix(r.URL.Path, "/api/v1/instances/")
	if r.Method == http.MethodPatch && instancePath && id != "" && !strings.Contains(id, "/") {
		return requireObjectFields(contents, "", []string{"keyLookupEnabled"})
	}

	return nil
}

func validateAcceptInvitationFields(contents []byte) error {
	var fields map[string]json.RawMessage

	err := json.Unmarshal(contents, &fields)
	if err != nil {
		return fmt.Errorf("decode invitation fields: %w", err)
	}

	err = requireFields(fields, "", []string{"token"})
	if err != nil {
		return err
	}

	var token string

	err = json.Unmarshal(fields["token"], &token)
	if err != nil {
		return fmt.Errorf("decode invitation token: %w", err)
	}

	if utf8.RuneCountInString(token) < minimumInvitationTokenRunes {
		return apperror.Invalid(
			"token",
			"invitation.invalid_token",
			"token must be at least 32 characters",
		)
	}

	return nil
}

// An omitted lookup setting defaults to true. JSON null is not a boolean.
func validateCreateInstanceFields(contents []byte) error {
	var fields map[string]json.RawMessage

	err := json.Unmarshal(contents, &fields)
	if err != nil {
		return fmt.Errorf("decode instance fields: %w", err)
	}

	if _, present := fields["keyLookupEnabled"]; present {
		return requireFields(fields, "", []string{"keyLookupEnabled"})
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
