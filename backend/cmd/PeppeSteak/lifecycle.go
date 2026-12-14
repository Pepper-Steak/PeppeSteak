package main

import (
	"context"

	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/system"
)

// recordLifecycleAudit writes a system-initiated start or stop event to the audit log.
func recordLifecycleAudit(
	ctx context.Context,
	auditLogger appaudit.Logger,
	action string,
	result outcome.Result,
	reason string,
) {
	if reason == "" {
		reason = "normal"
	}

	event := appaudit.Event{
		OccurredAt: system.Clock{}.Now(),
		RequestID:  system.RandomToken(),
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
