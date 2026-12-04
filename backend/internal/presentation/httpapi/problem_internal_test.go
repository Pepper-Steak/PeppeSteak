package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var errMalformedRequestBody = errors.New(`invalid JSON near "api_key=must-not-be-logged"`)

var errMalformedDatabase = errors.New("database disk image is malformed; session=secret-validator")

func TestInternalErrorLogKeepsCauseAndStageButHidesDetailsFromResponse(t *testing.T) {
	t.Parallel()

	var output strings.Builder

	logger := slog.New(slog.NewJSONHandler(&output, nil))
	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"/api/v1/ssh-keys",
		http.NoBody,
	)
	response := httptest.NewRecorder()
	err := fmt.Errorf("load SSH key record: %w", errMalformedDatabase)

	handleResponseError(logger)(response, request, err)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}

	if strings.Contains(response.Body.String(), "malformed") ||
		strings.Contains(response.Body.String(), "secret-validator") {
		t.Fatalf("response exposed internal error details: %s", response.Body.String())
	}

	var record map[string]any

	decodeErr := json.Unmarshal(
		[]byte(strings.TrimSpace(output.String())),
		&record,
	)
	if decodeErr != nil {
		t.Fatalf("invalid JSON log: %v", decodeErr)
	}

	if record["error_stage"] != "load SSH key record" ||
		record["error"] != "database disk image is malformed; session=[redacted]" {
		t.Fatalf("log lacks a safe cause and stage: %+v", record)
	}

	if strings.Contains(output.String(), "secret-validator") {
		t.Fatalf("log contains a session validator: %s", output.String())
	}
}

func TestMalformedRequestLogDoesNotIncludeInputText(t *testing.T) {
	t.Parallel()

	var output strings.Builder

	logger := slog.New(slog.NewJSONHandler(&output, nil))
	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/api/v1/ssh-keys",
		http.NoBody,
	)
	response := httptest.NewRecorder()
	handleRequestError(logger)(response, request, errMalformedRequestBody)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}

	if strings.Contains(output.String(), "must-not-be-logged") ||
		strings.Contains(output.String(), "invalid JSON") {
		t.Fatalf("request input leaked into application log: %s", output.String())
	}

	if !strings.Contains(output.String(), "httpapi.handleRequestError") {
		t.Fatalf("log lacks error stage: %s", output.String())
	}
}
