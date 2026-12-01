package identity

import (
	"context"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// KeyParser は OpenSSH 公開鍵の文字列をドメインの値に変換する。
// 不正な入力には domain.ErrMalformedKey、ErrPrivateKey、ErrUnsupportedKeyType のいずれかを返す。
type KeyParser interface {
	Parse(authorizedKey string) (domain.SSHPublicKey, error)
}

// Clock は現在時刻を提供する。テストでは時刻を固定できる。
type Clock interface {
	Now() time.Time
}

// IDGenerator は新しいエンティティの ID を生成する。
type IDGenerator interface {
	NewSSHKeyID() domain.SSHKeyID
}

// AuditEvent records a security decision without carrying credentials or request bodies.
type AuditEvent struct {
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

// AuditMetadata carries request details that are safe to include in an audit event.
type AuditMetadata struct {
	RequestID string
	SourceIP  string
	Method    string
}

type auditMetadataKey struct{}

// WithAuditMetadata stores request details for application use cases that record security events.
func WithAuditMetadata(ctx context.Context, metadata AuditMetadata) context.Context {
	return context.WithValue(ctx, auditMetadataKey{}, metadata)
}

// AuditMetadataFromContext returns request details set by the presentation layer.
func AuditMetadataFromContext(ctx context.Context) AuditMetadata {
	metadata, ok := ctx.Value(auditMetadataKey{}).(AuditMetadata)
	if !ok {
		return AuditMetadata{RequestID: "", SourceIP: "", Method: ""}
	}

	return metadata
}

// AuditRecorder appends security events to the audit store.
type AuditRecorder interface {
	Record(ctx context.Context, event *AuditEvent) error
}
