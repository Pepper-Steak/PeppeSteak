package identity_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

type auditCapture struct {
	event      appaudit.Event
	contextErr error
}

func (capture *auditCapture) Record(ctx context.Context, event *appaudit.Event) error {
	capture.event = *event
	capture.contextErr = ctx.Err()

	return nil
}

func TestAuditServiceBoundsTargetsAndPersistsAfterRequestCancellation(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	capture := &auditCapture{}
	audit := appaudit.NewService(capture, logger)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	target := strings.Repeat("é", 600)
	event := appaudit.Event{
		OccurredAt: time.Date(2026, 11, 6, 7, 0, 0, 0, time.UTC),
		RequestID:  "request-123",
		ActorID:    "alice",
		SourceIP:   "192.0.2.5",
		Method:     "POST",
		Action:     "csrf.denied",
		Target:     target,
		Result:     outcome.Denied(),
		Reason:     "csrf.origin_mismatch",
	}
	audit.Record(ctx, &event)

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

	err := json.Unmarshal(logs.Bytes(), &record)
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

func TestAuditServiceReplacesNonPrintableTargetCharacters(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	capture := &auditCapture{}
	audit := appaudit.NewService(capture, logger)
	event := appaudit.Event{Target: "ssh_key_id/missing\r\n\x00"}

	audit.Record(context.Background(), &event)

	const wantTarget = "ssh_key_id/missing\uFFFD\uFFFD\uFFFD"
	if capture.event.Target != wantTarget {
		t.Fatalf("stored target = %q, want %q", capture.event.Target, wantTarget)
	}

	var record map[string]any

	err := json.Unmarshal(logs.Bytes(), &record)
	if err != nil {
		t.Fatalf("decode audit log as JSON: %v", err)
	}

	if loggedTarget, ok := record["target"].(string); !ok || loggedTarget != wantTarget {
		t.Fatalf("logged target = %v, want %q", record["target"], wantTarget)
	}
}

func TestAuditRecordLevelFollowsResult(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		result outcome.Result
		level  string
	}{
		{"success", outcome.Success(), "INFO"},
		{"rejected", outcome.Rejected(), "WARN"},
		{"denied", outcome.Denied(), "WARN"},
		{"error", outcome.Error(), "ERROR"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var logs bytes.Buffer

			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			audit := appaudit.NewService(&auditCapture{}, logger)
			audit.Record(context.Background(), &appaudit.Event{Result: test.result})

			var record map[string]any

			err := json.Unmarshal(logs.Bytes(), &record)
			if err != nil {
				t.Fatalf("decode audit log as JSON: %v", err)
			}

			if record["level"] != test.level || record["result"] != test.result.String() {
				t.Fatalf("audit log = %v, want level %s result %s", record, test.level, test.result)
			}
		})
	}
}

type failingAuditRecorder struct{}

var errAuditStore = errors.New("audit store unavailable")

func (failingAuditRecorder) Record(context.Context, *appaudit.Event) error {
	return errAuditStore
}

// 保存の失敗は状態の知らせなので、result=success の行に故障を混ぜない。
func TestAuditPersistFailureLineHasNoResult(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	audit := appaudit.NewService(failingAuditRecorder{}, logger)
	audit.Record(context.Background(), &appaudit.Event{
		RequestID: "request-123",
		Action:    "ssh_key.register",
		Target:    "ssh_key/SHA256:abc",
		Result:    outcome.Success(),
	})

	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("log lines = %d, want 2: %s", len(lines), logs.String())
	}

	var failure map[string]any

	err := json.Unmarshal([]byte(lines[0]), &failure)
	if err != nil {
		t.Fatalf("decode persist failure log as JSON: %v", err)
	}

	if failure["msg"] != "persist audit record" || failure["level"] != "ERROR" {
		t.Fatalf("first line = %v, want the ERROR persist failure", failure)
	}

	if _, ok := failure["result"]; ok {
		t.Fatalf("persist failure line has result: %v", failure)
	}

	if failure["request_id"] != "request-123" || failure["action"] != "ssh_key.register" ||
		failure["target"] != "ssh_key/SHA256:abc" || failure["error"] != errAuditStore.Error() {
		t.Fatalf("persist failure line is missing fields to join the audit record: %v", failure)
	}
}
