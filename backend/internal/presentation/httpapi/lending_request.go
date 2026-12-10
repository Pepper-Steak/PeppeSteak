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

	if isLendingRoute(r) {
		return validateLendingRouteFields(r, contents)
	}

	if isComputeHostUpdate(r) {
		return validateUpdateComputeHostFields(contents)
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

func isLendingRoute(r *http.Request) bool {
	if r.Method == http.MethodPost && r.URL.Path == "/api/v1/admin/lendings" {
		return true
	}

	return r.Method == http.MethodPatch && lendingIDOf(r.URL.Path) != ""
}

func lendingIDOf(path string) string {
	id, underLendings := strings.CutPrefix(path, "/api/v1/admin/lendings/")
	if !underLendings || strings.Contains(id, "/") {
		return ""
	}

	return id
}

func validateLendingRouteFields(r *http.Request, contents []byte) error {
	if r.Method == http.MethodPatch {
		return validateUpdateLendingFields(contents)
	}

	return validateLendingFields(contents)
}

func quotaFieldNames() []string {
	return []string{"cpuCores", "memoryMiB", "storageGiB", "instanceCount", "publicNameCount"}
}

// null is not allowed for the optional fields, so an invalid field never lets the other one
// change. A present limits object needs every quota so omission or null is not read as 0.
func validateUpdateLendingFields(contents []byte) error {
	var fields map[string]json.RawMessage

	err := json.Unmarshal(contents, &fields)
	if err != nil {
		return fmt.Errorf("decode lending update fields: %w", err)
	}

	optional := []string{"expiresAt", "limits"}
	present := make([]string, 0, len(optional))

	for _, name := range optional {
		if _, exists := fields[name]; exists {
			present = append(present, name)
		}
	}

	err = requireFields(fields, "", present)
	if err != nil {
		return err
	}

	if _, hasLimits := fields["limits"]; hasLimits {
		return requireObjectFields(fields["limits"], "limits.", quotaFieldNames())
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

	return requireObjectFields(fields["limits"], "limits.", quotaFieldNames())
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
