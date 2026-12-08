package identity

import (
	"context"
	"fmt"

	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent"
)

// AuditRecorder appends security records to the identity audit table.
type AuditRecorder struct {
	client *ent.Client
}

// NewAuditRecorder creates an append-only audit writer backed by the identity database.
func NewAuditRecorder(client *ent.Client) *AuditRecorder {
	return &AuditRecorder{client: client}
}

// Record appends one audit record. There are deliberately no update or delete methods.
func (r *AuditRecorder) Record(ctx context.Context, event *appidentity.AuditEvent) error {
	_, err := r.client.AuditRecord.Create().
		SetOccurredAt(event.OccurredAt).
		SetRequestID(event.RequestID).
		SetActorID(event.ActorID).
		SetSourceIP(event.SourceIP).
		SetMethod(event.Method).
		SetAction(event.Action).
		SetTarget(event.Target).
		SetResult(event.Result.String()).
		SetReason(event.Reason).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("insert audit record: %w", err)
	}

	return nil
}
