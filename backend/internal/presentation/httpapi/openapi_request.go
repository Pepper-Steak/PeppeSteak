package httpapi

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapidefinition"
	kinopenapi "github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/legacy"
)

type requestBodyValidator struct {
	router routers.Router
}

const (
	acceptInvitationOperationID = "acceptInvitation"
	requiredFieldCode           = "request.required_field"
	requiredFieldMessage        = "field is required and cannot be null"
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

func newRequestBodyValidator() (*requestBodyValidator, error) {
	loader := kinopenapi.NewLoader()

	document, err := loader.LoadFromData(openapidefinition.Document())
	if err != nil {
		return nil, fmt.Errorf("load embedded OpenAPI document: %w", err)
	}

	router, err := legacy.NewRouter(document)
	if err != nil {
		return nil, fmt.Errorf("build OpenAPI request router: %w", err)
	}

	return &requestBodyValidator{router: router}, nil
}

func (v *requestBodyValidator) validate(r *http.Request, contents []byte) error {
	routeRequest := r.Clone(r.Context())
	routeURL := *r.URL
	routeURL.Scheme = ""
	routeURL.Host = ""
	routeURL.User = nil
	routeRequest.URL = &routeURL

	route, pathParams, _ := v.router.FindRoute(routeRequest)
	if route == nil || route.Operation == nil || route.Operation.RequestBody == nil ||
		route.Operation.RequestBody.Value == nil {
		return nil
	}

	if !hasOpenAPIRequestValidation(route.Operation.OperationID) {
		return nil
	}

	request := r.Clone(r.Context())
	request.Body = io.NopCloser(bytes.NewReader(contents))
	request.Header = r.Header.Clone()
	// The existing JSON decoder accepts JSON bodies without a Content-Type header.
	// Validate against the documented JSON schema without introducing a new media-type check.
	request.Header.Set("Content-Type", "application/json")

	input := &openapi3filter.RequestValidationInput{
		Request:      request,
		PathParams:   pathParams,
		QueryParams:  nil,
		Route:        route,
		ParamDecoder: nil,
		Options: &openapi3filter.Options{
			ExcludeRequestBody:                false,
			ExcludeRequestQueryParams:         false,
			ExcludeResponseBody:               false,
			ExcludeReadOnlyValidations:        false,
			ExcludeWriteOnlyValidations:       false,
			IncludeResponseStatus:             false,
			MultiError:                        true,
			RegexCompiler:                     nil,
			RejectWhenRequestBodyNotSpecified: false,
			AuthenticationFunc:                nil,
			SkipSettingDefaults:               true,
			KeepValidatedValue:                false,
			SchemaValidationOptions:           nil,
		},
	}

	validationErr := openapi3filter.ValidateRequestBody(
		r.Context(),
		input,
		route.Operation.RequestBody.Value,
	)
	if validationErr == nil {
		return nil
	}

	return mapOpenAPIRequestError(route, validationErr)
}

func mapOpenAPIRequestError(route *routers.Route, err error) error {
	requestErr, ok := errors.AsType[*openapi3filter.RequestError](err)
	if !ok {
		return nil
	}

	for _, schemaErr := range findSchemaErrors(requestErr.Err) {
		mappedErr := mapOpenAPISchemaError(route.Operation.OperationID, schemaErr)
		if mappedErr != nil {
			return mappedErr
		}
	}

	// Other schema failures remain with the existing decoder and application rules, which
	// preserve their established malformed-request and domain-specific problem responses.
	return nil
}

func mapOpenAPISchemaError(operationID string, schemaErr *kinopenapi.SchemaError) error {
	field := schemaErrorField(schemaErr)
	switch schemaErr.SchemaField {
	case "required", "nullable":
		if operationID == "createInstance" && schemaErr.SchemaField == "required" {
			return nil
		}

		return apperror.Invalid(
			field,
			requiredFieldCode,
			requiredFieldMessage,
		)
	case "type":
		if schemaErr.Value == nil && requiredRootBodyWasChecked(operationID) {
			return apperror.Invalid(
				field,
				requiredFieldCode,
				requiredFieldMessage,
			)
		}
	case "minLength":
		if operationID == acceptInvitationOperationID && field == "token" {
			return apperror.Invalid(
				field,
				"invitation.invalid_token",
				"token must be at least 32 characters",
			)
		}
	default:
		return nil
	}

	return nil
}

func requiredRootBodyWasChecked(operationID string) bool {
	switch operationID {
	case acceptInvitationOperationID, "adminCreateLending", "updateInstance":
		return true
	default:
		return false
	}
}

// Keep preflight validation to operations that already had it, preserving existing errors elsewhere.
func hasOpenAPIRequestValidation(operationID string) bool {
	switch operationID {
	case acceptInvitationOperationID,
		"adminCreateLending",
		"adminUpdateLending",
		"adminUpdateComputeHost",
		"createInstance",
		"updateInstance":
		return true
	default:
		return false
	}
}

func findSchemaErrors(err error) []*kinopenapi.SchemaError {
	multiple, ok := errors.AsType[kinopenapi.MultiError](err)
	if ok {
		schemaErrors := make([]*kinopenapi.SchemaError, 0, len(multiple))
		for _, nested := range multiple {
			schemaErrors = append(schemaErrors, findSchemaErrors(nested)...)
		}

		return schemaErrors
	}

	schemaErr, ok := errors.AsType[*kinopenapi.SchemaError](err)
	if !ok {
		return nil
	}

	if schemaErr.Origin != nil {
		if nested := findSchemaErrors(schemaErr.Origin); len(nested) > 0 {
			return nested
		}
	}

	return []*kinopenapi.SchemaError{schemaErr}
}

func schemaErrorField(schemaErr *kinopenapi.SchemaError) string {
	parts := schemaErr.JSONPointer()
	if schemaErr.Value == nil && schemaErr.Schema != nil && len(schemaErr.Schema.Required) > 0 {
		parts = append(parts, schemaErr.Schema.Required[0])
	}

	return strings.Join(parts, ".")
}
