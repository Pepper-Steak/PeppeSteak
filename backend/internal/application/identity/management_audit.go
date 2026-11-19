package identity

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

func (s *ManagementService) record(ctx context.Context, action string, err error) {
	if s.audit == nil {
		return
	}

	metadata := AuditMetadataFromContext(ctx)
	caller, _ := PrincipalFromContext(ctx)

	result, reason := "success", ""
	if err != nil {
		result = "error"
		reason = "identity.failed"

		problem, ok := apperror.As(managementError(err))
		if ok {
			reason = problem.Code
		}
	}

	event := AuditEvent{
		OccurredAt: s.clock.Now().UTC(),
		RequestID:  metadata.RequestID,
		ActorID:    caller.UserID,
		SourceIP:   metadata.SourceIP,
		Method:     metadata.Method,
		Action:     action,
		Target:     "identity",
		Result:     result,
		Reason:     reason,
	}
	s.audit.Record(ctx, &event)
}
