// Package identity は呼び出し元と SSH 公開鍵に関するユースケースを定義する。
package identity

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// maxSaveAttempts はバージョン競合後の再読込と再試行の回数を制限する（D-36）。
// SQLite の書き込みは同時に1つだけなので、競合はまれに起こる。
const maxSaveAttempts = 3

// Service は identity のユースケースを実装する。
type Service struct {
	users  domain.Repository
	parser KeyParser
	clock  Clock
	ids    IDGenerator
	audit  AuditRecorder
	logger *slog.Logger
}

// NewService はユースケースに必要な port を渡して Service を作る。
func NewService(
	users domain.Repository,
	parser KeyParser,
	clock Clock,
	ids IDGenerator,
	audit AuditRecorder,
	logger *slog.Logger,
) *Service {
	return &Service{users: users, parser: parser, clock: clock, ids: ids, audit: audit, logger: logger}
}

// MeView は Frontend に表示するログイン中の利用者を表す。
type MeView struct {
	ID          string
	DisplayName string
	Role        string
}

// SSHKeyView は Frontend に表示する登録済みの公開鍵を表す。
type SSHKeyView struct {
	ID          string
	Name        string
	Fingerprint string
	CreatedAt   time.Time
}

// GetMe は呼び出し元のプロフィールを返す。
func (s *Service) GetMe(ctx context.Context, caller Principal) (MeView, error) {
	user, err := s.findUser(ctx, caller)
	if err != nil {
		return MeView{ID: "", DisplayName: "", Role: ""}, err
	}

	return MeView{
		ID:          string(user.ID()),
		DisplayName: user.DisplayName(),
		Role:        string(user.Role()),
	}, nil
}

// ListSSHKeys は呼び出し元の公開鍵の一覧を返す。
func (s *Service) ListSSHKeys(ctx context.Context, caller Principal) ([]SSHKeyView, error) {
	user, err := s.findUser(ctx, caller)
	if err != nil {
		return nil, err
	}

	views := make([]SSHKeyView, 0, len(user.SSHKeys()))
	for _, key := range user.SSHKeys() {
		views = append(views, toView(key))
	}

	return views, nil
}

// RegisterSSHKey は新しい公開鍵を解析し、呼び出し元に登録する。
func (s *Service) RegisterSSHKey(
	ctx context.Context,
	caller Principal,
	name, authorizedKey string,
) (SSHKeyView, error) {
	publicKey, err := s.parser.Parse(authorizedKey)
	if err != nil {
		return SSHKeyView{}, toKeyError(err)
	}

	keyID := s.ids.NewSSHKeyID()
	var registeredKey SSHKeyView

	err = s.update(ctx, caller, func(user *domain.User) error {
		err := user.AddSSHKey(keyID, name, publicKey, s.clock.Now())
		if err != nil {
			return err
		}

		for _, key := range user.SSHKeys() {
			if key.ID() == keyID {
				registeredKey = toView(key)
				return nil
			}
		}

		return errors.New("added ssh key was not found in user")
	})
	if err != nil {
		return SSHKeyView{}, err
	}

	return registeredKey, nil
}

// DeleteSSHKey は呼び出し元の公開鍵を削除する。他の利用者の鍵 ID は、
// 存在しない ID と同じく対象なしとして扱う。
func (s *Service) DeleteSSHKey(ctx context.Context, caller Principal, keyID string) error {
	err := s.update(ctx, caller, func(user *domain.User) error {
		return user.RemoveSSHKey(domain.SSHKeyID(keyID))
	})
	if !isNotFoundError(err) {
		return err
	}

	s.recordDeleteDenied(ctx, caller, keyID)

	return err
}

func (s *Service) recordDeleteDenied(ctx context.Context, caller Principal, keyID string) {
	metadata := AuditMetadataFromContext(ctx)
	event := AuditEvent{
		OccurredAt: s.clock.Now().UTC(),
		RequestID:  metadata.RequestID,
		ActorID:    caller.UserID,
		SourceIP:   metadata.SourceIP,
		Action:     "ssh_key.delete",
		Target:     truncateAuditTarget("ssh_key/" + keyID),
		Result:     "denied",
		Reason:     "ssh_key.not_found",
	}

	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()

	if err := s.audit.Record(auditCtx, event); err != nil {
		s.logger.ErrorContext(
			ctx,
			"persist audit record",
			slog.String("request_id", event.RequestID),
			slog.String("user_id", event.ActorID),
			slog.String("source_ip", event.SourceIP),
			slog.String("action", event.Action),
			slog.String("result", event.Result),
			slog.Any("error", err),
		)
	}

	s.logger.InfoContext(
		ctx,
		"security decision",
		slog.Time("occurred_at", event.OccurredAt),
		slog.String("request_id", event.RequestID),
		slog.String("user_id", event.ActorID),
		slog.String("source_ip", event.SourceIP),
		slog.String("action", event.Action),
		slog.String("target", event.Target),
		slog.String("result", event.Result),
		slog.String("reason", event.Reason),
	)
}

func isNotFoundError(err error) bool {
	appErr, ok := apperror.As(err)

	return ok && appErr.Kind == apperror.KindNotFound && appErr.Code == "ssh_key.not_found"
}

func truncateAuditTarget(target string) string {
	const maxAuditTargetRunes = 512

	runes := []rune(target)
	if len(runes) > maxAuditTargetRunes {
		return string(runes[:maxAuditTargetRunes])
	}

	return target
}

func (s *Service) findUser(ctx context.Context, caller Principal) (domain.User, error) {
	user, err := s.users.FindByID(ctx, domain.UserID(caller.UserID))
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, apperror.Unauthenticated()
	}

	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}

// update は呼び出し元を読み込み、変更して保存する。バージョン競合時は
// 読み直して変更を再適用し、業務ルールを再確認する。
func (s *Service) update(
	ctx context.Context,
	caller Principal,
	change func(*domain.User) error,
) error {
	for range maxSaveAttempts {
		user, err := s.findUser(ctx, caller)
		if err != nil {
			return err
		}

		err = change(&user)
		if err != nil {
			return toKeyError(err)
		}

		err = s.users.Save(ctx, user)
		if errors.Is(err, domain.ErrVersionConflict) {
			continue
		}

		if err != nil {
			return toKeyError(err)
		}

		return nil
	}

	return apperror.New(
		apperror.KindConflict,
		"request.concurrent_update",
		"the data changed while saving; try again",
	)
}

func toView(key domain.SSHKey) SSHKeyView {
	return SSHKeyView{
		ID:          string(key.ID()),
		Name:        key.Name(),
		Fingerprint: key.PublicKey().Fingerprint(),
		CreatedAt:   key.CreatedAt(),
	}
}

// toKeyError はドメインのエラーをクライアントが対処できるエラーに変換する。
// 未知のエラーはそのまま返し、presentation で HTTP 500 に変換する。
func toKeyError(err error) error {
	switch {
	case errors.Is(err, domain.ErrUnsupportedKeyType):
		return apperror.Invalid(
			"publicKey",
			"ssh_key.unsupported_type",
			"only ssh-ed25519 keys are accepted",
		)
	case errors.Is(err, domain.ErrPrivateKey):
		return apperror.Invalid(
			"publicKey",
			"ssh_key.private_key",
			"this looks like a private key; paste the .pub file",
		)
	case errors.Is(err, domain.ErrMalformedKey):
		return apperror.Invalid("publicKey", "ssh_key.malformed", "not a valid OpenSSH public key")
	case errors.Is(err, domain.ErrInvalidSSHKeyName):
		return apperror.Invalid("name", "ssh_key.invalid_name", "name must be 1 to 64 characters")
	case errors.Is(err, domain.ErrDuplicateSSHKey), errors.Is(err, domain.ErrFingerprintTaken):
		return apperror.New(
			apperror.KindConflict,
			"ssh_key.already_registered",
			"this key is already registered",
		)
	case errors.Is(err, domain.ErrSSHKeyNotFound):
		return apperror.NotFound("ssh_key.not_found")
	default:
		return err
	}
}
