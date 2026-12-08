package identity

import (
	"context"
	"log/slog"
	"time"
	"unicode"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

const (
	auditRecordTimeout  = 2 * time.Second
	maxAuditTargetRunes = 512
)

// AuditLogger decorates the audit store with consistent bounds and structured logging.
type AuditLogger interface {
	Record(ctx context.Context, event *AuditEvent)
}

// AuditDecision はユースケースが判断した操作の対象と結果。
type AuditDecision struct {
	Action string
	Target string
	Result outcome.Result
	Reason string
}

// RecordRequestDecision は操作した利用者、時刻、リクエスト情報を加えて監査に記録する。
func RecordRequestDecision(
	ctx context.Context,
	logger AuditLogger,
	clock Clock,
	caller Principal,
	decision AuditDecision,
) {
	if logger == nil {
		return
	}

	metadata := AuditMetadataFromContext(ctx)
	event := AuditEvent{
		OccurredAt: clock.Now().UTC(),
		RequestID:  metadata.RequestID,
		ActorID:    caller.UserID,
		SourceIP:   metadata.SourceIP,
		Method:     metadata.Method,
		Action:     decision.Action,
		Target:     decision.Target,
		Result:     decision.Result,
		Reason:     decision.Reason,
	}
	logger.Record(ctx, &event)
}

// AuditService records and logs security and lifecycle events.
type AuditService struct {
	recorder AuditRecorder
	logger   *slog.Logger
}

// NewAuditService builds the shared audit decorator used by application and presentation.
func NewAuditService(recorder AuditRecorder, logger *slog.Logger) *AuditService {
	if logger == nil {
		logger = slog.Default()
	}

	return &AuditService{recorder: recorder, logger: logger}
}

// Record bounds persistence, clips untrusted targets, and writes one consistent log entry.
// The caller's event is not modified.
func (s *AuditService) Record(ctx context.Context, original *AuditEvent) {
	event := *original

	event.Target = TruncateAuditTarget(event.Target)
	if event.Result == outcome.Success() && event.Reason == "" {
		event.Reason = "normal"
	}

	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), auditRecordTimeout)
	defer cancel()

	var err error
	if s.recorder != nil {
		err = s.recorder.Record(auditCtx, &event)
	}

	attributes := []slog.Attr{
		slog.Time("occurred_at", event.OccurredAt),
		slog.String("request_id", event.RequestID),
		slog.String("user_id", event.ActorID),
		slog.String("source_ip", event.SourceIP),
		slog.String("action", event.Action),
		slog.String("target", event.Target),
		event.Result.Attr(),
		slog.String("reason", event.Reason),
	}
	if event.Method != "" {
		attributes = append(attributes, slog.String("method", event.Method))
	}

	if err != nil {
		// 保存の失敗は状態の知らせなので result を付けない。続く "audit record" の行とは
		// request_id・action・target でつなぐ。
		s.logger.LogAttrs(
			ctx,
			slog.LevelError,
			"persist audit record",
			slog.String("request_id", event.RequestID),
			slog.String("action", event.Action),
			slog.String("target", event.Target),
			slog.Any("error", err),
		)
	}

	s.logger.LogAttrs(ctx, event.Result.Level(), "audit record", attributes...)
}

// TruncateAuditTarget replaces non-printable characters and bounds target data before storage or logs.
func TruncateAuditTarget(target string) string {
	runes := make([]rune, 0, maxAuditTargetRunes)
	for _, char := range target {
		if len(runes) == maxAuditTargetRunes {
			break
		}

		if !unicode.IsPrint(char) {
			char = '\uFFFD'
		}

		runes = append(runes, char)
	}

	return string(runes)
}
