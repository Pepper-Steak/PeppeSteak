// Package identity は呼び出し元と SSH 公開鍵に関するユースケースを定義する。
package identity

import (
	"context"
	"errors"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/retry"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// Service は identity のユースケースを実装する。
type Service struct {
	users  domain.Repository
	parser KeyParser
	clock  appclock.Clock
	ids    IDGenerator
	audit  appaudit.Logger
	// organizations は GET /me の所属の判定に使う。組織を読まない組み立てでは NoOrganizations を渡す。
	organizations domain.OrganizationReader
}

// NewService はユースケースに必要な port を渡して Service を作る。
func NewService(
	users domain.Repository,
	organizations domain.OrganizationReader,
	parser KeyParser,
	clock appclock.Clock,
	ids IDGenerator,
	audit appaudit.Logger,
) *Service {
	return &Service{
		users:         users,
		parser:        parser,
		clock:         clock,
		ids:           ids,
		audit:         audit,
		organizations: organizations,
	}
}

// SSHKeyView は Frontend に表示する登録済みの公開鍵を表す。
type SSHKeyView struct {
	ID          string
	Name        string
	Fingerprint string
	CreatedAt   time.Time
}

// ListSSHKeys は呼び出し元の公開鍵の一覧を返す。
func (s *Service) ListSSHKeys(
	ctx context.Context,
	caller appactor.Principal,
) ([]SSHKeyView, error) {
	user, err := s.loadCaller(ctx, caller)
	if err != nil {
		return nil, err
	}

	keys := user.SSHKeys()

	views := make([]SSHKeyView, 0, len(keys))
	for _, key := range keys {
		views = append(views, sshKeyView(key))
	}

	return views, nil
}

// RegisterSSHKey は新しい公開鍵を解析し、呼び出し元に登録する。
func (s *Service) RegisterSSHKey(
	ctx context.Context,
	caller appactor.Principal,
	name, authorizedKey string,
) (SSHKeyView, error) {
	publicKey, err := s.parser.Parse(authorizedKey)
	if err != nil {
		return SSHKeyView{}, toKeyError(err)
	}

	keyID := s.ids.NewSSHKeyID()
	createdAt := s.clock.Now()

	err = s.updateCaller(ctx, caller, func(user *domain.User) error {
		return user.AddSSHKey(keyID, name, publicKey, createdAt)
	})
	if err != nil {
		return SSHKeyView{}, err
	}

	appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
		Action: "ssh_key.register",
		Target: "ssh_key/" + publicKey.Fingerprint(),
		Result: outcome.Success(),
		Reason: "",
	})

	return SSHKeyView{
		ID:          string(keyID),
		Name:        name,
		Fingerprint: publicKey.Fingerprint(),
		CreatedAt:   createdAt,
	}, nil
}

// DeleteSSHKey は呼び出し元の公開鍵を削除する。他の利用者の鍵 ID は、
// 存在しない ID と同じく対象なしとして扱う。
func (s *Service) DeleteSSHKey(ctx context.Context, caller appactor.Principal, keyID string) error {
	var removedKey domain.SSHKey

	err := s.updateCaller(ctx, caller, func(user *domain.User) error {
		var removeErr error

		removedKey, removeErr = user.RemoveSSHKey(domain.SSHKeyID(keyID))

		return removeErr
	})
	if err == nil {
		appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
			Action: "ssh_key.delete",
			Target: "ssh_key/" + removedKey.PublicKey().Fingerprint(),
			Result: outcome.Success(),
			Reason: "",
		})

		return nil
	}

	if !isSSHKeyNotFound(err) {
		return err
	}

	appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
		Action: "ssh_key.delete",
		Target: "ssh_key_id/" + keyID,
		Result: outcome.Rejected(),
		Reason: codeSSHKeyNotFound,
	})

	return err
}

func isSSHKeyNotFound(err error) bool {
	appErr, ok := apperror.As(err)

	return ok && appErr.Kind == apperror.KindNotFound && appErr.Code == codeSSHKeyNotFound
}

func (s *Service) loadCaller(ctx context.Context, caller appactor.Principal) (domain.User, error) {
	user, err := s.users.FindByID(ctx, domain.UserID(caller.UserID))
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, apperror.Unauthenticated()
	}

	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}

// updateCaller は呼び出し元を読み込み、変更して保存する。バージョン競合時は
// 読み直して変更を再適用し、業務ルールを再確認する。
func (s *Service) updateCaller(
	ctx context.Context,
	caller appactor.Principal,
	change func(*domain.User) error,
) error {
	return retry.Run(domain.ErrVersionConflict, func() error {
		user, err := s.loadCaller(ctx, caller)
		if err != nil {
			return err
		}

		err = change(&user)
		if err != nil {
			return toKeyError(err)
		}

		return toKeyError(s.users.Save(ctx, user))
	})
}

func sshKeyView(key domain.SSHKey) SSHKeyView {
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
	return apperror.Map(err, keyErrors)
}

const (
	publicKeyField     = "publicKey"
	codeSSHKeyNotFound = "ssh_key.not_found"
)

//nolint:gochecknoglobals // immutable domain-to-API error lookup table
var keyErrors = []apperror.Mapping{
	{
		Target: domain.ErrUnsupportedKeyType, Kind: apperror.KindInvalid,
		Code: "ssh_key.unsupported_type", Field: publicKeyField,
		Message: "only ssh-ed25519 keys are accepted",
	},
	{
		Target: domain.ErrPrivateKey, Kind: apperror.KindInvalid,
		Code: "ssh_key.private_key", Field: publicKeyField,
		Message: "this looks like a private key; paste the .pub file",
	},
	{
		Target: domain.ErrMalformedKey, Kind: apperror.KindInvalid,
		Code: "ssh_key.malformed", Field: publicKeyField, Message: "not a valid OpenSSH public key",
	},
	{
		Target: domain.ErrInvalidSSHKeyName, Kind: apperror.KindInvalid,
		Code: "ssh_key.invalid_name", Field: "name", Message: "name must be 1 to 64 characters",
	},
	{
		Target: domain.ErrSSHKeyLimitExceeded, Kind: apperror.KindConflict,
		Code: "ssh_key.limit_reached", Field: "",
		Message: "this account has reached the SSH key limit",
	},
	{
		Target: domain.ErrDuplicateSSHKey, Kind: apperror.KindConflict,
		Code: "ssh_key.already_registered", Field: "", Message: "this key is already registered",
	},
	{
		Target: domain.ErrFingerprintTaken, Kind: apperror.KindConflict,
		Code: "ssh_key.already_registered", Field: "", Message: "this key is already registered",
	},
	{
		Target: domain.ErrSSHKeyNotFound, Kind: apperror.KindNotFound,
		Code: codeSSHKeyNotFound, Field: "", Message: "",
	},
}
