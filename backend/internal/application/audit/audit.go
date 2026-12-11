// Package audit defines shared audit contracts and consistent recording behavior.
package audit

import (
	"context"
	"log/slog"
	"time"
	"unicode"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

const (
	recordTimeout  = 2 * time.Second
	maxTargetRunes = 512
)

// Event records a security decision without credentials or request bodies.
type Event struct {
	OccurredAt time.Time
	RequestID  string
	ActorID    string
	SourceIP   string
	Method     string
	Action     string
	Target     string
	Result     outcome.Result
	Reason     string
}

// Metadata contains request details safe to include in an audit event.
type Metadata struct {
	RequestID string
	SourceIP  string
	Method    string
}

type metadataKey struct{}

// WithMetadata stores request metadata for application use cases.
func WithMetadata(ctx context.Context, metadata Metadata) context.Context {
	return context.WithValue(ctx, metadataKey{}, metadata)
}

// MetadataFromContext returns request metadata set by presentation.
func MetadataFromContext(ctx context.Context) Metadata {
	metadata, ok := ctx.Value(metadataKey{}).(Metadata)
	if !ok {
		return Metadata{RequestID: "", SourceIP: "", Method: ""}
	}

	return metadata
}

// Recorder appends events to the audit store.
type Recorder interface {
	Record(ctx context.Context, event *Event) error
}

// Logger decorates the audit store with consistent bounds and structured logging.
type Logger interface {
	Record(ctx context.Context, event *Event)
}

// Decision describes the target and result of an application decision.
type Decision struct {
	Action string
	Target string
	Result outcome.Result
	Reason string
}

// RecordRequestDecision adds caller and request information before recording.
func RecordRequestDecision(
	ctx context.Context,
	logger Logger,
	current clock.Clock,
	caller actor.Principal,
	decision Decision,
) {
	if logger == nil {
		return
	}

	metadata := MetadataFromContext(ctx)
	event := Event{
		OccurredAt: current.Now().UTC(),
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

// Service bounds persistence, clips untrusted targets, and writes one consistent log entry.
type Service struct {
	recorder Recorder
	logger   *slog.Logger
}

// NewService builds the shared audit decorator.
func NewService(recorder Recorder, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}

	return &Service{recorder: recorder, logger: logger}
}

// Record persists and logs a copy of the event.
func (s *Service) Record(ctx context.Context, original *Event) {
	event := *original

	event.Target = TruncateTarget(event.Target)
	if event.Result == outcome.Success() && event.Reason == "" {
		event.Reason = "normal"
	}

	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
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
		s.logger.LogAttrs(ctx, slog.LevelError, "persist audit record",
			slog.String("request_id", event.RequestID), slog.String("action", event.Action),
			slog.String("target", event.Target), slog.Any("error", err))
	}

	s.logger.LogAttrs(ctx, event.Result.Level(), "audit record", attributes...)
}

// TruncateTarget replaces non-printable characters and bounds target data.
func TruncateTarget(target string) string {
	runes := make([]rune, 0, maxTargetRunes)
	for _, char := range target {
		if len(runes) == maxTargetRunes {
			break
		}

		if !unicode.IsPrint(char) {
			char = '\uFFFD'
		}

		runes = append(runes, char)
	}

	return string(runes)
}
