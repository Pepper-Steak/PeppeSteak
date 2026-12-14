package compute_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/unavailable"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

var errProxmoxDown = errors.New("proxmox unreachable")

// templateFixture は保存・読み取り・監査の呼び出し順を events に記録する。
type templateFixture struct {
	items     map[string]domain.RegisteredTemplate
	events    []string
	existing  map[string]bool // "host/vmid" -> テンプレートとして存在する
	readErr   error
	conflicts int
	audits    []appaudit.Event
	inTx      bool
	readInTx  bool
	nextID    int
	roles     map[string]string
}

func newTemplateFixture() *templateFixture {
	return &templateFixture{
		items:    map[string]domain.RegisteredTemplate{},
		existing: map[string]bool{"a/100": true, "b/200": true},
		roles:    map[string]string{"owner": "owner", "alice": "borrower"},
	}
}

func (f *templateFixture) Transact(_ context.Context, apply func(compute.TemplateTx) error) error {
	f.events = append(f.events, "transact")
	f.inTx = true

	defer func() { f.inTx = false }()

	snapshot := maps.Clone(f.items)

	err := apply(f)
	if err == nil && f.conflicts > 0 {
		f.conflicts--
		f.items = snapshot // 競合で取り消した書き込みは残らない

		return compute.ErrConcurrentUpdate
	}

	return err
}

func (f *templateFixture) Templates(context.Context) ([]domain.RegisteredTemplate, error) {
	result := make([]domain.RegisteredTemplate, 0, len(f.items))
	for _, item := range f.items {
		result = append(result, item)
	}

	return result, nil
}

func (f *templateFixture) Template(
	_ context.Context,
	id string,
) (domain.RegisteredTemplate, error) {
	item, found := f.items[id]
	if !found {
		return domain.RegisteredTemplate{}, domain.ErrTemplateNotFound
	}

	return item, nil
}

func (f *templateFixture) Save(_ context.Context, item domain.RegisteredTemplate) error {
	f.events = append(f.events, "save")
	f.items[item.ID()] = item

	return nil
}

func (f *templateFixture) MissingSources(
	_ context.Context,
	sources []domain.TemplateSource,
) ([]domain.TemplateSource, error) {
	f.events = append(f.events, "read")
	f.readInTx = f.readInTx || f.inTx

	if f.readErr != nil {
		return nil, f.readErr
	}

	var missing []domain.TemplateSource

	for _, source := range sources {
		if !f.existing[source.HostID()+"/"+itoa(source.VMID())] {
			missing = append(missing, source)
		}
	}

	return missing, nil
}

func itoa(value int) string {
	digits := ""
	for value > 0 {
		digits = string(rune('0'+value%10)) + digits
		value /= 10
	}

	return digits
}

func (f *templateFixture) NewTemplateID() string {
	f.nextID++

	return "tpl-" + itoa(f.nextID)
}

func (f *templateFixture) Now() time.Time {
	return time.Date(2030, 1, 1, 0, 0, f.nextID, 0, time.UTC)
}

func (f *templateFixture) IsLender(_ context.Context, caller appactor.Principal) (bool, error) {
	role, found := f.roles[caller.UserID]
	if !found {
		return false, apperror.Unauthenticated()
	}

	return role == "owner", nil
}

func (f *templateFixture) Record(_ context.Context, event *appaudit.Event) {
	f.events = append(f.events, "audit")
	f.audits = append(f.audits, *event)
}

func (f *templateFixture) service() *compute.TemplateAdmin {
	return compute.NewTemplateAdmin(f, f, f, f, f, f)
}

func asUser(user string) context.Context {
	// Role は信用されないことを確かめるため、常に owner と申告する。
	return appactor.WithPrincipal(
		context.Background(),
		appactor.Principal{UserID: user, Role: "owner"},
	)
}

func validRegistration() *compute.RegisterTemplateCommand {
	return &compute.RegisterTemplateCommand{
		Name: "Ubuntu",
		Sources: []compute.TemplateSourceData{
			{ComputeHostID: "a", VMID: 100},
			{ComputeHostID: "b", VMID: 200},
		},
	}
}

func callerFrom(ctx context.Context) appactor.Principal {
	caller, _ := appactor.PrincipalFromContext(ctx)

	return caller
}

func requireCode(t *testing.T, err error, kind apperror.Kind, code string) {
	t.Helper()

	appErr, ok := apperror.As(err)
	if !ok || appErr.Kind != kind || appErr.Code != code {
		t.Fatalf("err = %v, want kind %d code %s", err, kind, code)
	}
}

func TestTemplateAdminAuthorization(t *testing.T) {
	t.Parallel()

	calls := map[string]func(*compute.TemplateAdmin, context.Context) error{
		"list": func(s *compute.TemplateAdmin, ctx context.Context) error {
			_, err := s.List(ctx, callerFrom(ctx))

			return err
		},
		"register": func(s *compute.TemplateAdmin, ctx context.Context) error {
			_, err := s.Register(ctx, callerFrom(ctx), validRegistration())

			return err
		},
		"update": func(s *compute.TemplateAdmin, ctx context.Context) error {
			enabled := false
			_, err := s.Update(
				ctx,
				callerFrom(ctx),
				"x",
				compute.UpdateTemplateCommand{Enabled: &enabled},
			)

			return err
		},
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fixture := newTemplateFixture()

			err := call(fixture.service(), context.Background())
			requireCode(t, err, apperror.KindUnauthenticated, "auth.unauthenticated")

			err = call(fixture.service(), asUser("alice"))
			requireCode(t, err, apperror.KindForbidden, "auth.owner_required")

			if len(fixture.items) != 0 || slices.Contains(fixture.events, "read") ||
				slices.Contains(fixture.events, "save") {
				t.Fatalf("non-owner reached the registry: %v", fixture.events)
			}

			if len(fixture.audits) != 1 || fixture.audits[0].Action != "authorization.denied" {
				t.Fatalf("audits = %+v", fixture.audits)
			}
		})
	}
}

func TestTemplateAdminUnwired(t *testing.T) {
	t.Parallel()

	fixture := newTemplateFixture()
	unwired := compute.NewTemplateAdmin(
		unavailable.Store[compute.TemplateTx]{Reason: "template registry is unavailable"},
		compute.UnavailableTemplateSources{},
		fixture,
		fixture,
		fixture,
		fixture,
	)

	_, err := unwired.List(context.Background(), callerFrom(context.Background()))
	requireCode(t, err, apperror.KindUnauthenticated, "auth.unauthenticated")

	// 未接続でも、貸し手の確認が先に働く。
	_, err = unwired.List(asUser("alice"), callerFrom(asUser("alice")))
	requireCode(t, err, apperror.KindForbidden, "auth.owner_required")

	_, err = unwired.List(asUser("owner"), callerFrom(asUser("owner")))
	requireCode(t, err, apperror.KindUnavailable, "api.not_implemented")

	_, err = unwired.Register(asUser("owner"), callerFrom(asUser("owner")), validRegistration())
	requireCode(t, err, apperror.KindUnavailable, "api.not_implemented")

	enabled := false

	_, err = unwired.Update(
		asUser("owner"),
		callerFrom(asUser("owner")),
		"x",
		compute.UpdateTemplateCommand{Name: nil, Enabled: &enabled},
	)
	requireCode(t, err, apperror.KindUnavailable, "api.not_implemented")
}

func TestRegisterTemplateRejectsRegisteredSource(t *testing.T) {
	t.Parallel()

	ctx := asUser("owner")
	fixture := newTemplateFixture()
	fixture.existing["a/101"] = true

	first, err := fixture.service().Register(ctx, callerFrom(ctx), &compute.RegisterTemplateCommand{
		Name:    "first",
		Sources: []compute.TemplateSourceData{{ComputeHostID: "a", VMID: 100}},
	})
	if err != nil {
		t.Fatal(err)
	}

	same := &compute.RegisterTemplateCommand{
		Name:    "again",
		Sources: []compute.TemplateSourceData{{ComputeHostID: "a", VMID: 100}},
	}

	_, err = fixture.service().Register(ctx, callerFrom(ctx), same)
	requireCode(t, err, apperror.KindConflict, "template.source_registered")

	if len(fixture.items) != 1 {
		t.Fatalf("stored = %d", len(fixture.items))
	}

	// 同じホストでも VMID が違えば登録できる。
	_, err = fixture.service().Register(ctx, callerFrom(ctx), &compute.RegisterTemplateCommand{
		Name:    "other vmid",
		Sources: []compute.TemplateSourceData{{ComputeHostID: "a", VMID: 101}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 無効にしたテンプレートの組も登録できない。
	disabled := false

	_, err = fixture.service().
		Update(ctx, callerFrom(ctx), first.ID, compute.UpdateTemplateCommand{Enabled: &disabled})
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.service().Register(ctx, callerFrom(ctx), same)
	requireCode(t, err, apperror.KindConflict, "template.source_registered")

	if len(fixture.items) != 2 {
		t.Fatalf("stored = %d", len(fixture.items))
	}
}

func TestRegisterTemplate(t *testing.T) {
	t.Parallel()

	fixture := newTemplateFixture()

	view, err := fixture.service().
		Register(asUser("owner"), callerFrom(asUser("owner")), validRegistration())
	if err != nil {
		t.Fatal(err)
	}

	if view.ID != "tpl-1" || view.Name != "Ubuntu" || !view.Enabled || len(view.Sources) != 2 ||
		view.Sources[1] != (compute.TemplateSourceData{ComputeHostID: "b", VMID: 200}) {
		t.Fatalf("view = %+v", view)
	}

	if len(fixture.items) != 1 {
		t.Fatalf("saved = %d", len(fixture.items))
	}

	// Proxmox の読み取りは transaction の外で、保存より前に行う。監査は保存の後。
	want := []string{"read", "transact", "save", "audit"}
	if !slices.Equal(fixture.events, want) || fixture.readInTx {
		t.Fatalf("events = %v, read inside transaction = %v", fixture.events, fixture.readInTx)
	}

	audit := fixture.audits[0]
	if audit.Action != "template.register" || audit.Target != "tpl-1" || audit.ActorID != "owner" {
		t.Fatalf("audit = %+v", audit)
	}
}

func TestRegisterTemplateRejections(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		command *compute.RegisterTemplateCommand
		code    string
	}{
		"missing source": {
			&compute.RegisterTemplateCommand{
				Name:    "x",
				Sources: []compute.TemplateSourceData{{ComputeHostID: "a", VMID: 101}},
			},
			"template.source_not_found",
		},
		"unregistered host": {
			&compute.RegisterTemplateCommand{
				Name:    "x",
				Sources: []compute.TemplateSourceData{{ComputeHostID: "ghost", VMID: 100}},
			},
			"template.source_not_found",
		},
		"one of two missing": {
			&compute.RegisterTemplateCommand{
				Name: "x",
				Sources: []compute.TemplateSourceData{
					{ComputeHostID: "a", VMID: 100},
					{ComputeHostID: "b", VMID: 999},
				},
			},
			"template.source_not_found",
		},
		"duplicate host": {
			&compute.RegisterTemplateCommand{
				Name: "x",
				Sources: []compute.TemplateSourceData{
					{ComputeHostID: "a", VMID: 100},
					{ComputeHostID: "a", VMID: 101},
				},
			},
			"template.duplicate_host",
		},
		"no sources": {
			&compute.RegisterTemplateCommand{Name: "x", Sources: nil},
			"template.no_sources",
		},
		"low vmid": {
			&compute.RegisterTemplateCommand{
				Name:    "x",
				Sources: []compute.TemplateSourceData{{ComputeHostID: "a", VMID: 99}},
			},
			"template.invalid_source",
		},
		"blank name": {
			&compute.RegisterTemplateCommand{
				Name:    " ",
				Sources: []compute.TemplateSourceData{{ComputeHostID: "a", VMID: 100}},
			},
			"template.invalid_name",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fixture := newTemplateFixture()

			_, err := fixture.service().
				Register(asUser("owner"), callerFrom(asUser("owner")), test.command)
			requireCode(t, err, apperror.KindInvalid, test.code)

			if len(fixture.items) != 0 || slices.Contains(fixture.events, "transact") ||
				len(fixture.audits) != 0 {
				t.Fatalf("rejected registration left effects: %v", fixture.events)
			}
		})
	}
}

func TestRegisterTemplateValidatesBeforeReadingProxmox(t *testing.T) {
	t.Parallel()

	fixture := newTemplateFixture()

	_, err := fixture.service().Register(
		asUser("owner"),
		callerFrom(asUser("owner")),
		&compute.RegisterTemplateCommand{Name: "x", Sources: nil},
	)
	if err == nil || slices.Contains(fixture.events, "read") {
		t.Fatalf("invalid input reached Proxmox: %v, %v", err, fixture.events)
	}
}

func TestRegisterTemplateReadFailure(t *testing.T) {
	t.Parallel()

	fixture := newTemplateFixture()
	fixture.readErr = errProxmoxDown

	_, err := fixture.service().
		Register(asUser("owner"), callerFrom(asUser("owner")), validRegistration())
	if !errors.Is(err, errProxmoxDown) || len(fixture.items) != 0 ||
		slices.Contains(fixture.events, "transact") {
		t.Fatalf("err = %v, events = %v", err, fixture.events)
	}
}

func TestUpdateTemplate(t *testing.T) {
	t.Parallel()

	fixture := newTemplateFixture()
	service := fixture.service()

	view, err := service.Register(asUser("owner"), callerFrom(asUser("owner")), validRegistration())
	if err != nil {
		t.Fatal(err)
	}

	enabled, name := false, "Ubuntu 26.04"

	fixture.events, fixture.audits = nil, nil

	updated, err := service.Update(
		asUser("owner"),
		callerFrom(asUser("owner")),
		view.ID,
		compute.UpdateTemplateCommand{Name: &name, Enabled: &enabled},
	)
	if err != nil || updated.Name != name || updated.Enabled || len(updated.Sources) != 2 ||
		!updated.CreatedAt.Equal(view.CreatedAt) {
		t.Fatalf("updated = %+v, err = %v", updated, err)
	}

	if len(fixture.audits) != 1 || fixture.audits[0].Action != "template.update" ||
		fixture.audits[0].Target != view.ID {
		t.Fatalf("audits = %+v", fixture.audits)
	}

	// Disabled templates stay in the admin list but are hidden from the catalog.
	listed, err := service.List(asUser("owner"), callerFrom(asUser("owner")))
	if err != nil || len(listed) != 1 || listed[0].Enabled {
		t.Fatalf("listed = %+v, err = %v", listed, err)
	}

	catalog := compute.NewCatalog(catalogOf{fixture}, nil)

	visible, err := catalog.ListTemplates(asUser("alice"), callerFrom(asUser("alice")))
	if err != nil || len(visible) != 0 {
		t.Fatalf("catalog = %+v, err = %v", visible, err)
	}
}

type catalogOf struct{ fixture *templateFixture }

func (c catalogOf) ListTemplates(ctx context.Context) ([]domain.Template, error) {
	items, err := c.fixture.Templates(ctx)
	if err != nil {
		return nil, err
	}

	projected := make([]domain.Template, 0, len(items))
	for _, item := range items {
		projected = append(projected, item.Catalog())
	}

	return projected, nil
}

func TestUpdateTemplateRejections(t *testing.T) {
	t.Parallel()

	fixture := newTemplateFixture()
	service := fixture.service()

	view, err := service.Register(asUser("owner"), callerFrom(asUser("owner")), validRegistration())
	if err != nil {
		t.Fatal(err)
	}

	fixture.audits = nil
	blank, enabled := " ", true

	_, err = service.Update(
		asUser("owner"),
		callerFrom(asUser("owner")),
		"missing",
		compute.UpdateTemplateCommand{Enabled: &enabled},
	)
	requireCode(t, err, apperror.KindNotFound, "template.not_found")

	_, err = service.Update(
		asUser("owner"),
		callerFrom(asUser("owner")),
		view.ID,
		compute.UpdateTemplateCommand{},
	)
	requireCode(t, err, apperror.KindInvalid, "template.no_changes")

	_, err = service.Update(
		asUser("owner"),
		callerFrom(asUser("owner")),
		view.ID,
		compute.UpdateTemplateCommand{Name: &blank},
	)
	requireCode(t, err, apperror.KindInvalid, "template.invalid_name")

	if len(fixture.audits) != 0 || fixture.items[view.ID].Name() != "Ubuntu" {
		t.Fatalf("failed update left effects: %+v", fixture.audits)
	}
}

func TestTemplateStoreConflictIsRetried(t *testing.T) {
	t.Parallel()

	fixture := newTemplateFixture()
	fixture.conflicts = 2

	_, err := fixture.service().
		Register(asUser("owner"), callerFrom(asUser("owner")), validRegistration())
	if err != nil || len(fixture.audits) != 1 {
		t.Fatalf("err = %v, audits = %d", err, len(fixture.audits))
	}

	fixture.conflicts = 3
	fixture.existing["a/101"] = true

	_, err = fixture.service().
		Register(asUser("owner"), callerFrom(asUser("owner")), &compute.RegisterTemplateCommand{
			Name:    "Debian",
			Sources: []compute.TemplateSourceData{{ComputeHostID: "a", VMID: 101}},
		})
	requireCode(t, err, apperror.KindConflict, "request.concurrent_update")
}

func TestListTemplatesIsOrderedByRegistration(t *testing.T) {
	t.Parallel()

	fixture := newTemplateFixture()
	service := fixture.service()

	for _, vmid := range []int{101, 102, 103} {
		fixture.existing["a/"+itoa(vmid)] = true

		_, err := service.Register(
			asUser("owner"),
			callerFrom(asUser("owner")),
			&compute.RegisterTemplateCommand{
				Name:    "Ubuntu",
				Sources: []compute.TemplateSourceData{{ComputeHostID: "a", VMID: vmid}},
			},
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	listed, err := service.List(asUser("owner"), callerFrom(asUser("owner")))
	if err != nil || len(listed) != 3 || listed[0].ID != "tpl-1" || listed[2].ID != "tpl-3" {
		t.Fatalf("listed = %+v, err = %v", listed, err)
	}
}
