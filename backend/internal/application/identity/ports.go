package identity

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// KeyParser は OpenSSH 公開鍵の文字列をドメインの値に変換する。
// 不正な入力には domain.ErrMalformedKey、ErrPrivateKey、ErrUnsupportedKeyType のいずれかを返す。
type KeyParser interface {
	Parse(authorizedKey string) (domain.SSHPublicKey, error)
}

// Clock は現在時刻を提供する。テストでは時刻を固定できる。
type Clock = clock.Clock

// IDGenerator は新しいエンティティの ID を生成する。
type IDGenerator interface {
	NewSSHKeyID() domain.SSHKeyID
}

// AuditEvent remains an alias for identity callers.
type AuditEvent = audit.Event

// AuditMetadata remains an alias for identity callers.
type AuditMetadata = audit.Metadata

// AuditRecorder remains an alias for identity callers.
type AuditRecorder = audit.Recorder

// WithAuditMetadata stores request details for application use cases that record security events.
func WithAuditMetadata(ctx context.Context, metadata AuditMetadata) context.Context {
	return audit.WithMetadata(ctx, metadata)
}

// AuditMetadataFromContext returns request details set by the presentation layer.
func AuditMetadataFromContext(ctx context.Context) AuditMetadata {
	return audit.MetadataFromContext(ctx)
}
