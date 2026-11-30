// Package identity は呼び出し元と SSH 公開鍵に関するユースケースを定義する。
package identity

import (
	"context"
	"errors"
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
	audit  AuditLogger
}

// NewService はユースケースに必要な port を渡して Service を作る。
func NewService(
	users domain.Repository,
	parser KeyParser,
	clock Clock,
	ids IDGenerator,
	audit AuditLogger,
) *Service {
	return &Service{users: users, parser: parser, clock: clock, ids: ids, audit: audit}
}

// BorrowerView は呼び出し元が借り手として操作できる対象を表す。
// Kind は BorrowerKindUser か BorrowerKindOrganization。
type BorrowerView struct {
	Kind        string
	ID          string
	DisplayName string
	// OrganizationAdmin は、組織の借り手で呼び出し元がその組織の管理者のときに true（D-82）。
	OrganizationAdmin bool
}

// MeView は Frontend に表示するログイン中の利用者を表す。
// Borrowers は本人を先頭に、所属が有効な組織を続ける。
type MeView struct {
	ID          string
	DisplayName string
	Role        string
	// CanCreateOrganization は招待制の組織を申請できる立場かを表す（D-79）。
	CanCreateOrganization bool
	Borrowers             []BorrowerView
}

// NewMeView は保存済みの利用者から MeView を作る。
// 組織と所属は identity に未実装のため、借り手は本人だけになり、組織は申請できない（Issue #10）。
func NewMeView(user *domain.User) MeView {
	return MeView{
		ID:                    string(user.ID()),
		DisplayName:           user.DisplayName(),
		Role:                  string(user.Role()),
		CanCreateOrganization: false,
		Borrowers: []BorrowerView{{
			Kind:              BorrowerKindUser,
			ID:                string(user.ID()),
			DisplayName:       user.DisplayName(),
			OrganizationAdmin: false,
		}},
	}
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
		return MeView{}, err
	}

	return NewMeView(&user), nil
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
	createdAt := s.clock.Now()

	err = s.update(ctx, caller, func(user *domain.User) error {
		return user.AddSSHKey(keyID, name, publicKey, createdAt)
	})
	if err != nil {
		return SSHKeyView{}, err
	}

	s.recordSSHKeyChange(
		ctx,
		caller,
		"ssh_key/"+publicKey.Fingerprint(),
		"ssh_key.register",
		"success",
		"",
	)

	return SSHKeyView{
		ID:          string(keyID),
		Name:        name,
		Fingerprint: publicKey.Fingerprint(),
		CreatedAt:   createdAt,
	}, nil
}

// DeleteSSHKey は呼び出し元の公開鍵を削除する。他の利用者の鍵 ID は、
// 存在しない ID と同じく対象なしとして扱う。
func (s *Service) DeleteSSHKey(ctx context.Context, caller Principal, keyID string) error {
	fingerprint := ""

	err := s.update(ctx, caller, func(user *domain.User) error {
		fingerprint = ""

		for _, key := range user.SSHKeys() {
			if key.ID() == domain.SSHKeyID(keyID) {
				fingerprint = key.PublicKey().Fingerprint()

				break
			}
		}

		return user.RemoveSSHKey(domain.SSHKeyID(keyID))
	})
	if err == nil {
		s.recordSSHKeyChange(
			ctx,
			caller,
			"ssh_key/"+fingerprint,
			"ssh_key.delete",
			"success",
			"",
		)

		return nil
	}

	if !isNotFoundError(err) {
		return err
	}

	s.recordSSHKeyChange(
		ctx,
		caller,
		"ssh_key_id/"+keyID,
		"ssh_key.delete",
		"denied",
		"ssh_key.not_found",
	)

	return err
}

func (s *Service) recordSSHKeyChange(
	ctx context.Context,
	caller Principal,
	target string,
	action, result, reason string,
) {
	if s.audit == nil {
		return
	}

	metadata := AuditMetadataFromContext(ctx)
	event := AuditEvent{
		OccurredAt: s.clock.Now().UTC(),
		RequestID:  metadata.RequestID,
		ActorID:    caller.UserID,
		SourceIP:   metadata.SourceIP,
		Method:     metadata.Method,
		Action:     action,
		Target:     target,
		Result:     result,
		Reason:     reason,
	}

	s.audit.Record(ctx, &event)
}

func isNotFoundError(err error) bool {
	appErr, ok := apperror.As(err)

	return ok && appErr.Kind == apperror.KindNotFound && appErr.Code == "ssh_key.not_found"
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
	case errors.Is(err, domain.ErrSSHKeyLimitExceeded):
		return apperror.New(
			apperror.KindConflict,
			"ssh_key.limit_reached",
			"this account has reached the SSH key limit",
		)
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
