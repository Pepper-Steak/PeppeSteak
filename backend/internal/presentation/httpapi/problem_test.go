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

func TestInternalErrorLogKeepsCauseAndStageButHidesDetailsFromResponse(t *testing.T) {
	t.Parallel()

	var output strings.Builder
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/ssh-keys", nil)
	response := httptest.NewRecorder()
	err := fmt.Errorf(
		"load SSH key record: %w",
		errors.New("database disk image is malformed; session=secret-validator"),
	)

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
