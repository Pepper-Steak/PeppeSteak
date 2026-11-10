package identity_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
)

type auditCapture struct {
	event      app.AuditEvent
	contextErr error
}

func (capture *auditCapture) Record(ctx context.Context, event app.AuditEvent) error {
	capture.event = event
	capture.contextErr = ctx.Err()

	return nil
}

func TestAuditServiceBoundsTargetsAndPersistsAfterRequestCancellation(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	capture := &auditCapture{}
	audit := app.NewAuditService(capture, logger)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	target := strings.Repeat("é", 600)
	event := app.AuditEvent{
		OccurredAt: time.Date(2026, 11, 6, 7, 0, 0, 0, time.UTC),
		RequestID:  "request-123",
		ActorID:    "alice",
		SourceIP:   "192.0.2.5",
		Method:     "POST",
		Action:     "csrf.denied",
		Target:     target,
		Result:     "denied",
		Reason:     "csrf.origin_mismatch",
	}
	audit.Record(ctx, event)

	if capture.contextErr != nil {
		t.Fatalf(
			"audit persistence context error = %v, want an uncanceled context",
			capture.contextErr,
		)
	}
	if runes := []rune(capture.event.Target); len(runes) != 512 {
		t.Fatalf("stored audit target has %d runes, want 512", len(runes))
	}
	if !strings.Contains(logs.String(), `"method":"POST"`) ||
		!strings.Contains(logs.String(), `"reason":"csrf.origin_mismatch"`) {
		t.Fatalf("audit record log is missing structured fields: %s", logs.String())
	}

	var record map[string]any
	err := json.Unmarshal([]byte(logs.String()), &record)
	if err != nil {
		t.Fatalf("decode audit log as JSON: %v", err)
	}
	loggedTarget, ok := record["target"].(string)
	if !ok {
		t.Fatalf("logged target = %v, want string", record["target"])
	}
	if len([]rune(loggedTarget)) != 512 {
		t.Fatalf("logged target has %d runes, want 512", len([]rune(loggedTarget)))
	}
}
