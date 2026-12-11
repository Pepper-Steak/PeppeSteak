package compute

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

const (
	ownerRole          = "owner"
	maxTemplateRetries = 3
)

// TemplateStore はテンプレートの登録簿を1つのトランザクションで読み書きする。
// 競合で書き込みを取り消したときは ErrConcurrentUpdate を返す。
type TemplateStore interface {
	Transact(ctx context.Context, apply func(TemplateTx) error) error
}

// TemplateTx は同じトランザクションの中で登録簿を読み書きする。
type TemplateTx interface {
	// Templates は無効にしたものを含む全件を返す。
	Templates() ([]domain.RegisteredTemplate, error)
	// Template は存在しなければ domain.ErrTemplateNotFound を返す。
	Template(id string) (domain.RegisteredTemplate, error)
	// Save は登録と変更の両方に使う。公開カタログ（TemplateReader）も同じ登録簿を読む。
	// 同じ提供ホストと VMID の組を別のテンプレートに保存できないよう、実装は
	// (提供ホスト, VMID) の一意制約かロックで競合しても重複を許さない。
	// 違反したときは domain.ErrTemplateSourceRegistered を返す。
	Save(template domain.RegisteredTemplate) error
}

// TemplateSourceReader は提供ホストの Proxmox を読み、VMID がテンプレートとして存在するかを調べる。
// 読むだけで外部を変えない。実装は #10 で行う。DB のトランザクションの外で呼ぶ。
type TemplateSourceReader interface {
	// MissingSources は、テンプレートとして存在しない組を返す。
	// 登録のない提供ホストの組も存在しないものとして返す。すべて存在すれば空を返す。
	MissingSources(
		ctx context.Context,
		sources []domain.TemplateSource,
	) ([]domain.TemplateSource, error)
}

// TemplateIDGenerator は新しいテンプレートの ID を作る。
type TemplateIDGenerator interface {
	NewTemplateID() string
}

// TemplateSourceData は提供ホストごとのテンプレートの VMID を表す DTO。
type TemplateSourceData struct {
	ComputeHostID string
	VMID          int
}

// RegisterTemplateCommand は貸し手が用意したテンプレートの登録依頼。
type RegisterTemplateCommand struct {
	Name    string
	Sources []TemplateSourceData
}

// UpdateTemplateCommand は変える項目だけを持つ。nil は変えないことを示す。
type UpdateTemplateCommand struct {
	Name    *string
	Enabled *bool
}

// AdminTemplateView は貸し手向けのテンプレートの表示。
type AdminTemplateView struct {
	ID        string
	Name      string
	Enabled   bool
	Sources   []TemplateSourceData
	CreatedAt time.Time
}

// TemplateAdmin は貸し手によるテンプレートの登録・変更・一覧のユースケース。
type TemplateAdmin struct {
	store  TemplateStore
	reader TemplateSourceReader
	access LenderAccess
	ids    TemplateIDGenerator
	clock  identity.Clock
	audit  appaudit.Logger
}

// NewTemplateAdmin は port を受け取る。store・reader・ids のどれかが nil の間は 501 を返す。
func NewTemplateAdmin(
	store TemplateStore,
	reader TemplateSourceReader,
	access LenderAccess,
	ids TemplateIDGenerator,
	clock identity.Clock,
	audit appaudit.Logger,
) *TemplateAdmin {
	return &TemplateAdmin{
		store:  store,
		reader: reader,
		access: access,
		ids:    ids,
		clock:  clock,
		audit:  audit,
	}
}

// List は無効にしたものを含む全テンプレートを登録順に返す。
func (s *TemplateAdmin) List(ctx context.Context) ([]AdminTemplateView, error) {
	_, err := s.authorize(ctx)
	if err != nil {
		return nil, err
	}

	var views []AdminTemplateView

	err = s.transact(ctx, func(tx TemplateTx) error {
		templates, readErr := tx.Templates()
		if readErr != nil {
			return readErr
		}

		slices.SortStableFunc(templates, compareTemplates)

		views = make([]AdminTemplateView, 0, len(templates))
		for _, item := range templates {
			views = append(views, adminView(item))
		}

		return nil
	})
	if err != nil {
		return nil, templateError(err)
	}

	return views, nil
}

// Register はテンプレートを登録する。
// Proxmox の読み取りは DB のトランザクションの外で行い、保存だけをトランザクションに入れる。
func (s *TemplateAdmin) Register(
	ctx context.Context,
	command *RegisterTemplateCommand,
) (AdminTemplateView, error) {
	caller, err := s.authorize(ctx)
	if err != nil {
		return AdminTemplateView{}, err
	}

	sources, err := toSources(command.Sources)
	if err != nil {
		return AdminTemplateView{}, templateError(err)
	}

	registered, err := domain.RegisterTemplate(
		s.ids.NewTemplateID(),
		command.Name,
		sources,
		s.clock.Now().UTC(),
	)
	if err != nil {
		return AdminTemplateView{}, templateError(err)
	}

	missing, err := s.reader.MissingSources(ctx, registered.Sources())
	if err != nil {
		return AdminTemplateView{}, err
	}

	if len(missing) > 0 {
		return AdminTemplateView{}, apperror.Invalid(
			"sources",
			"template.source_not_found",
			"a template does not exist at the specified host and VMID",
		)
	}

	err = s.transact(ctx, func(tx TemplateTx) error {
		existing, readErr := tx.Templates()
		if readErr != nil {
			return readErr
		}

		ensureErr := domain.EnsureSourcesUnregistered(existing, registered)
		if ensureErr != nil {
			return ensureErr
		}

		return tx.Save(registered)
	})
	if err != nil {
		return AdminTemplateView{}, templateError(err)
	}

	s.record(ctx, caller, "template.register", registered.ID())

	return adminView(registered), nil
}

// Update は表示名と有効・無効を変更する。削除はしない。
func (s *TemplateAdmin) Update(
	ctx context.Context,
	id string,
	command UpdateTemplateCommand,
) (AdminTemplateView, error) {
	caller, err := s.authorize(ctx)
	if err != nil {
		return AdminTemplateView{}, err
	}

	if command.Name == nil && command.Enabled == nil {
		return AdminTemplateView{}, apperror.Invalid(
			"body",
			"template.no_changes",
			"specify name or enabled",
		)
	}

	var changed domain.RegisteredTemplate

	err = s.transact(ctx, func(tx TemplateTx) error {
		current, findErr := tx.Template(id)
		if findErr != nil {
			return findErr
		}

		var applyErr error

		changed, applyErr = applyTemplateUpdate(current, command)
		if applyErr != nil {
			return applyErr
		}

		return tx.Save(changed)
	})
	if err != nil {
		return AdminTemplateView{}, templateError(err)
	}

	s.record(ctx, caller, "template.update", id)

	return adminView(changed), nil
}

func applyTemplateUpdate(
	current domain.RegisteredTemplate,
	command UpdateTemplateCommand,
) (domain.RegisteredTemplate, error) {
	if command.Name != nil {
		renamed, err := current.Rename(*command.Name)
		if err != nil {
			return domain.RegisteredTemplate{}, err
		}

		current = renamed
	}

	if command.Enabled != nil {
		if *command.Enabled {
			current = current.Enable()
		} else {
			current = current.Disable()
		}
	}

	return current, nil
}

// authorize は未認証を 401、貸し手でない利用者を 403 にし、配線前なら 501 にする。
func (s *TemplateAdmin) authorize(ctx context.Context) (appactor.Principal, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return appactor.Principal{}, err
	}

	if s == nil || s.access == nil {
		return appactor.Principal{}, unavailable()
	}

	profile, err := s.access.GetMe(ctx, caller)
	if err != nil {
		return appactor.Principal{}, err
	}

	if profile.ID != caller.UserID {
		return appactor.Principal{}, apperror.Unauthenticated()
	}

	if profile.Role != ownerRole {
		appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
			Action: "authorization.denied",
			Target: "template",
			Result: outcome.Denied(),
			Reason: "auth.owner_required",
		})

		return appactor.Principal{}, apperror.New(
			apperror.KindForbidden,
			"auth.owner_required",
			"owner role required",
		)
	}

	if s.store == nil || s.reader == nil || s.ids == nil {
		return appactor.Principal{}, unavailable()
	}

	return caller, nil
}

func unavailable() error {
	return apperror.NotImplemented("template registry is unavailable")
}

func (s *TemplateAdmin) transact(ctx context.Context, apply func(TemplateTx) error) error {
	var err error

	for range maxTemplateRetries {
		err = s.store.Transact(ctx, apply)
		if !errors.Is(err, ErrConcurrentUpdate) {
			return err
		}
	}

	return err
}

func (s *TemplateAdmin) record(
	ctx context.Context,
	caller appactor.Principal,
	action, target string,
) {
	appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
		Action: action,
		Target: target,
		Result: outcome.Success(),
		Reason: auditReasonNormal,
	})
}

func toSources(data []TemplateSourceData) ([]domain.TemplateSource, error) {
	sources := make([]domain.TemplateSource, 0, len(data))

	for _, item := range data {
		source, err := domain.NewTemplateSource(item.ComputeHostID, item.VMID)
		if err != nil {
			return nil, err
		}

		sources = append(sources, source)
	}

	return sources, nil
}

func adminView(item domain.RegisteredTemplate) AdminTemplateView {
	sources := item.Sources()
	data := make([]TemplateSourceData, 0, len(sources))

	for _, source := range sources {
		data = append(data, TemplateSourceData{ComputeHostID: source.HostID(), VMID: source.VMID()})
	}

	return AdminTemplateView{
		ID:        item.ID(),
		Name:      item.Name(),
		Enabled:   item.Enabled(),
		Sources:   data,
		CreatedAt: item.CreatedAt(),
	}
}

func compareTemplates(a, b domain.RegisteredTemplate) int {
	if order := a.CreatedAt().Compare(b.CreatedAt()); order != 0 {
		return order
	}

	return strings.Compare(a.ID(), b.ID())
}

func templateError(err error) error {
	switch {
	case errors.Is(err, domain.ErrTemplateNotFound):
		return apperror.NotFound("template.not_found")
	case errors.Is(err, domain.ErrInvalidTemplateName):
		return apperror.Invalid("name", "template.invalid_name", "name must be 1 to 64 characters")
	case errors.Is(err, domain.ErrInvalidTemplateSource):
		return apperror.Invalid(
			"sources",
			"template.invalid_source",
			"specify a compute host and a VMID from 100 to 999999999",
		)
	case errors.Is(err, domain.ErrNoTemplateSources):
		return apperror.Invalid("sources", "template.no_sources", "specify at least one source")
	case errors.Is(err, domain.ErrDuplicateTemplateHost):
		return apperror.Invalid(
			"sources",
			"template.duplicate_host",
			"specify each compute host only once",
		)
	case errors.Is(err, domain.ErrTemplateSourceRegistered):
		return apperror.New(
			apperror.KindConflict,
			"template.source_registered",
			"a template is already registered at the host and VMID",
		)
	case errors.Is(err, ErrConcurrentUpdate):
		return apperror.ConcurrentUpdate()
	default:
		return err
	}
}
