package compute

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Proxmox が VM に割り当てる VMID の範囲。範囲外の値は Proxmox に問い合わせる前に拒否する。
const (
	MinTemplateVMID = 100
	MaxTemplateVMID = 999_999_999
)

// テンプレートの登録・変更で守る不変条件の違反。
var (
	// ErrInvalidTemplateName は表示名が空白だけ、64 文字を超える、または制御文字・書式文字を含むことを示す。
	ErrInvalidTemplateName = errors.New("compute: invalid template name")
	// ErrInvalidTemplateSource は提供ホストの指定が空、または VMID が範囲外であることを示す。
	ErrInvalidTemplateSource = errors.New("compute: invalid template source")
	// ErrNoTemplateSources はテンプレートの登録先が1つもないことを示す。
	ErrNoTemplateSources = errors.New("compute: template has no sources")
	// ErrDuplicateTemplateHost は同じ提供ホストを複数回指定したことを示す。
	ErrDuplicateTemplateHost = errors.New("compute: duplicate template host")
	// ErrTemplateNotFound は指定したテンプレートが登録されていないことを示す。
	ErrTemplateNotFound = errors.New("compute: template not found")
	// ErrTemplateSourceRegistered は同じ提供ホストと VMID の組が登録済みのテンプレートにあることを示す。
	ErrTemplateSourceRegistered = errors.New("compute: template source already registered")
)

// TemplateSource は提供ホスト1台でのテンプレートの VMID を表す値オブジェクト。
// クラスタ化しないので、ホストごとに別の VMID を持つ。
type TemplateSource struct {
	hostID string
	vmid   int
}

// NewTemplateSource は提供ホストの ID と VMID の組を検証して作る。
func NewTemplateSource(hostID string, vmid int) (TemplateSource, error) {
	if strings.TrimSpace(hostID) == "" || !validTemplateVMID(vmid) {
		return TemplateSource{}, ErrInvalidTemplateSource
	}

	return TemplateSource{hostID: hostID, vmid: vmid}, nil
}

func validTemplateVMID(vmid int) bool {
	return vmid >= MinTemplateVMID && vmid <= MaxTemplateVMID
}

// HostID は提供ホストの ID を返す。
func (s TemplateSource) HostID() string { return s.hostID }

// VMID はそのホストでのテンプレートの VMID を返す。
func (s TemplateSource) VMID() int { return s.vmid }

// RegisteredTemplate は貸し手が登録したテンプレートの集約。
// 削除はせず、表示名の変更と有効・無効の切り替えだけを認める。
// 登録先のホストと VMID は登録後に変えない。
// 各操作は変更後の新しい値を返し、元の値を書き換えない。
type RegisteredTemplate struct {
	id        string
	name      string
	enabled   bool
	sources   []TemplateSource
	createdAt time.Time
}

// RegisterTemplate は有効な状態で新しいテンプレートを作る。
func RegisterTemplate(
	id, name string,
	sources []TemplateSource,
	now time.Time,
) (RegisteredTemplate, error) {
	return RestoreRegisteredTemplate(id, name, true, sources, now)
}

// RestoreRegisteredTemplate は保存済みの状態を検証して復元する。
func RestoreRegisteredTemplate(
	id, name string,
	enabled bool,
	sources []TemplateSource,
	createdAt time.Time,
) (RegisteredTemplate, error) {
	if strings.TrimSpace(id) == "" {
		return RegisteredTemplate{}, ErrInvalidTemplate
	}

	err := validateTemplateName(name)
	if err != nil {
		return RegisteredTemplate{}, err
	}

	err = validateTemplateSources(sources)
	if err != nil {
		return RegisteredTemplate{}, err
	}

	return RegisteredTemplate{
		id:        id,
		name:      name,
		enabled:   enabled,
		sources:   slices.Clone(sources),
		createdAt: createdAt,
	}, nil
}

// validateTemplateName は借り手のカタログにも出る表示名を検証する。
// 利用者の表示名や SSH 鍵の名前と同じく、NUL などの制御文字と、ゼロ幅文字や
// 文字の向きを変える書式文字（Cf）を拒否し、見た目と中身が食い違う名前を防ぐ。
func validateTemplateName(name string) error {
	if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > maxTemplateNameRunes ||
		strings.IndexFunc(name, isTemplateNameControl) >= 0 {
		return ErrInvalidTemplateName
	}

	return nil
}

func isTemplateNameControl(character rune) bool {
	return unicode.IsControl(character) || unicode.Is(unicode.Cf, character)
}

func validateTemplateSources(sources []TemplateSource) error {
	if len(sources) == 0 {
		return ErrNoTemplateSources
	}

	seen := make(map[string]struct{}, len(sources))

	for _, source := range sources {
		if strings.TrimSpace(source.hostID) == "" || !validTemplateVMID(source.vmid) {
			return ErrInvalidTemplateSource
		}

		_, duplicated := seen[source.hostID]
		if duplicated {
			return ErrDuplicateTemplateHost
		}

		seen[source.hostID] = struct{}{}
	}

	return nil
}

// ID returns the template's stable identifier.
func (t RegisteredTemplate) ID() string { return t.id }

// Name returns its display name.
func (t RegisteredTemplate) Name() string { return t.name }

// Enabled reports whether the template is offered for new VMs.
func (t RegisteredTemplate) Enabled() bool { return t.enabled }

// CreatedAt returns the registration time.
func (t RegisteredTemplate) CreatedAt() time.Time { return t.createdAt }

// Sources returns a copy of the per-host template VMIDs.
func (t RegisteredTemplate) Sources() []TemplateSource { return slices.Clone(t.sources) }

// Rename changes the display name.
func (t RegisteredTemplate) Rename(name string) (RegisteredTemplate, error) {
	err := validateTemplateName(name)
	if err != nil {
		return RegisteredTemplate{}, err
	}

	t.name = name
	t.sources = slices.Clone(t.sources)

	return t, nil
}

// Enable offers the template for new VMs. Enabling an enabled template changes nothing.
func (t RegisteredTemplate) Enable() RegisteredTemplate {
	t.enabled = true
	t.sources = slices.Clone(t.sources)

	return t
}

// Disable stops offering the template for new VMs. Existing VMs are full clones and are unaffected.
func (t RegisteredTemplate) Disable() RegisteredTemplate {
	t.enabled = false
	t.sources = slices.Clone(t.sources)

	return t
}

// Catalog returns the projection read by the public catalog.
func (t RegisteredTemplate) Catalog() Template {
	return Template{id: t.id, name: t.name, enabled: t.enabled}
}

// HasHost reports whether the template is registered on the host.
// Only such hosts may be placement candidates for the template.
func (t RegisteredTemplate) HasHost(hostID string) bool {
	return slices.ContainsFunc(t.sources, func(s TemplateSource) bool { return s.hostID == hostID })
}

// SharesSourceWith は、提供ホストと VMID が同じ組を両方のテンプレートが持つかを返す。
// 同じホストでも VMID が違えば共有とみなさない。
func (t RegisteredTemplate) SharesSourceWith(other RegisteredTemplate) bool {
	return slices.ContainsFunc(t.sources, func(s TemplateSource) bool {
		return slices.Contains(other.sources, s)
	})
}

// EnsureSourcesUnregistered は、新しいテンプレートの登録先が登録済みのテンプレートと
// 重ならないことを確かめる。無効にしたテンプレートも VM が参照するので対象に含める。
func EnsureSourcesUnregistered(
	registered []RegisteredTemplate,
	candidate RegisteredTemplate,
) error {
	if slices.ContainsFunc(registered, candidate.SharesSourceWith) {
		return ErrTemplateSourceRegistered
	}

	return nil
}
