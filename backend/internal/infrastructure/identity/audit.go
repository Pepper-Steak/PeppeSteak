package identity

import (
	"context"
	"database/sql"
	"fmt"

	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	identitysql "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/sqlc"
)

// AuditRecorder appends security records to the identity audit table.
type AuditRecorder struct {
	queries *identitysql.Queries
}

// NewAuditRecorder creates an append-only audit writer backed by the identity database.
func NewAuditRecorder(db *sql.DB) *AuditRecorder {
	return &AuditRecorder{queries: identitysql.New(db)}
}

// Record appends one audit record. There are deliberately no update or delete methods.
func (r *AuditRecorder) Record(ctx context.Context, event *appaudit.Event) error {
	err := r.queries.AddAuditRecord(ctx, identitysql.AddAuditRecordParams{
		OccurredAt: event.OccurredAt, RequestID: event.RequestID, ActorID: event.ActorID,
		SourceIp: event.SourceIP, Method: event.Method, Action: event.Action,
		Target: event.Target, Result: event.Result.String(), Reason: event.Reason,
	})
	if err != nil {
		return fmt.Errorf("insert audit record: %w", err)
	}

	return nil
}
