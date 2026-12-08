package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

// recordLifecycleAudit writes a system-initiated start or stop event to the audit log.
func recordLifecycleAudit(
	ctx context.Context,
	auditLogger appidentity.AuditLogger,
	logger *slog.Logger,
	action string,
	result outcome.Result,
	reason string,
) {
	if reason == "" {
		reason = "normal"
	}

	requestID, err := newLifecycleRequestID()
	if err != nil {
		logger.Error(
			"generate application lifecycle request ID",
			slog.String("action", action),
			slog.Any("error", err),
		)

		return
	}

	event := appidentity.AuditEvent{
		OccurredAt: time.Now().UTC(),
		RequestID:  requestID,
		ActorID:    "system",
		SourceIP:   "",
		Method:     "",
		Action:     action,
		Target:     "PeppeSteak",
		Result:     result,
		Reason:     reason,
	}
	if auditLogger != nil {
		auditLogger.Record(ctx, &event)
	}
}

func newLifecycleRequestID() (string, error) {
	var value [16]byte

	_, err := rand.Read(value[:])
	if err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}

	return hex.EncodeToString(value[:]), nil
}
