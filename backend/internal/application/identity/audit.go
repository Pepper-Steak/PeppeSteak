package identity

import (
	"context"
	"log/slog"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
)

// AuditLogger is a compatibility alias for the shared audit logging port.
type AuditLogger = audit.Logger

// AuditDecision is a compatibility alias for the shared audit decision type.
type AuditDecision = audit.Decision

// AuditService is a compatibility alias for the shared audit service.
type AuditService = audit.Service

// NewAuditService is retained for existing identity composition code.
func NewAuditService(recorder AuditRecorder, logger *slog.Logger) *AuditService {
	return audit.NewService(recorder, logger)
}

// RecordRequestDecision is retained for existing application call sites.
func RecordRequestDecision(
	ctx context.Context,
	logger AuditLogger,
	current Clock,
	caller actor.Principal,
	decision AuditDecision,
) {
	audit.RecordRequestDecision(ctx, logger, current, caller, decision)
}

// TruncateAuditTarget is retained for existing presentation call sites.
func TruncateAuditTarget(target string) string {
	return audit.TruncateTarget(target)
}
