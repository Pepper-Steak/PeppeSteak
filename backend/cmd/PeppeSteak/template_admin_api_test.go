package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/unavailable"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// templateRegistryFake は登録簿・Proxmox の読み取り・ID・役割の fake を1つにまとめる。
type templateRegistryFake struct {
	mu    sync.Mutex
	items map[string]domain.RegisteredTemplate
	next  int
}

func (f *templateRegistryFake) Transact(_ context.Context, apply func(app.TemplateTx) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	return apply(f)
}

func (f *templateRegistryFake) Templates(context.Context) ([]domain.RegisteredTemplate, error) {
	result := make([]domain.RegisteredTemplate, 0, len(f.items))
	for _, item := range f.items {
		result = append(result, item)
	}

	return result, nil
}

func (f *templateRegistryFake) Template(
	_ context.Context,
	id string,
) (domain.RegisteredTemplate, error) {
	item, found := f.items[id]
	if !found {
		return domain.RegisteredTemplate{}, domain.ErrTemplateNotFound
	}

	return item, nil
}

func (f *templateRegistryFake) Save(_ context.Context, item domain.RegisteredTemplate) error {
	f.items[item.ID()] = item

	return nil
}

// MissingSources は host "a" の VMID 100 と host "b" の VMID 200 だけが存在する。
func (*templateRegistryFake) MissingSources(
	_ context.Context,
	sources []domain.TemplateSource,
) ([]domain.TemplateSource, error) {
	var missing []domain.TemplateSource

	for _, source := range sources {
		known := (source.HostID() == "a" && source.VMID() == 100) ||
			(source.HostID() == "b" && source.VMID() == 200)
		if !known {
			missing = append(missing, source)
		}
	}

	return missing, nil
}

func (f *templateRegistryFake) NewTemplateID() string {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.next++

	return "tpl-" + strconv.Itoa(f.next)
}

func (*templateRegistryFake) Now() time.Time {
	return time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
}

func (*templateRegistryFake) IsLender(_ context.Context, caller appactor.Principal) (bool, error) {
	return caller.UserID == "owner", nil
}

// ListTemplates は公開カタログが同じ登録簿を読む様子を再現する。
func (f *templateRegistryFake) ListTemplates(ctx context.Context) ([]domain.Template, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	items, _ := f.Templates(ctx)
	projected := make([]domain.Template, 0, len(items))

	for _, item := range items {
		projected = append(projected, item.Catalog())
	}

	return projected, nil
}

// templateSessions は Cookie の値を利用者 ID とし、"owner" だけを貸し手にする。
type templateSessions struct{}

func (templateSessions) Authenticate(
	_ context.Context,
	token string,
) (appidentity.AuthenticatedSession, error) {
	return tokenSession(token), nil
}

type templateAPI struct {
	registry *templateRegistryFake
	client   *apiClient
}

func newTemplateAPI(t *testing.T) *templateAPI {
	t.Helper()

	registry := &templateRegistryFake{items: map[string]domain.RegisteredTemplate{}}
	service := app.NewTemplateAdmin(registry, registry, registry, registry, registry, nil)

	return newTemplateAPIWith(t, registry, service)
}

// newUnwiredTemplateAPI は保存と Proxmox の読み取りが未接続の状態を再現する。
func newUnwiredTemplateAPI(t *testing.T) *templateAPI {
	t.Helper()

	registry := &templateRegistryFake{items: map[string]domain.RegisteredTemplate{}}
	service := app.NewTemplateAdmin(
		unavailable.Store[app.TemplateTx]{Reason: "template registry is unavailable"},
		app.UnavailableTemplateSources{},
		registry,
		registry,
		registry,
		nil,
	)

	return newTemplateAPIWith(t, registry, service)
}

func newTemplateAPIWith(
	t *testing.T,
	registry *templateRegistryFake,
	service *app.TemplateAdmin,
) *templateAPI {
	t.Helper()

	server := httpapi.NewServer(httpapi.Handlers{
		Compute:       pres.NewHandler(app.NewCatalog(registry, nil)),
		Instances:     pres.Handler{},
		TemplateAdmin: pres.NewTemplateAdminHandler(service),
	})

	return &templateAPI{
		registry: registry,
		client:   newTestAPI(t, withAPI(server, templateSessions{})),
	}
}

func (api *templateAPI) call(
	t *testing.T,
	user, method, path, body string,
) *httptest.ResponseRecorder {
	t.Helper()

	headers := map[string]string{"Origin": testOrigin, "Sec-Fetch-Site": "same-origin"}

	if body != "" {
		headers["Content-Type"] = "application/json"
	}

	if user != "" {
		headers["Cookie"] = httpapi.SessionCookieName + "=" + user
	}

	return api.client.rawRecorder(method, "/api/v1"+path, []byte(body), headers)
}

func expectTemplateProblem(
	t *testing.T,
	rec *httptest.ResponseRecorder,
	status int,
	code string,
) {
	t.Helper()

	var problem struct {
		Code string `json:"code"`
	}

	err := json.Unmarshal(rec.Body.Bytes(), &problem)
	if rec.Code != status || err != nil || problem.Code != code {
		t.Fatalf("status %d body %s, want %d %s", rec.Code, rec.Body, status, code)
	}
}

const registerBody = `{"name":"Ubuntu","sources":[{"computeHostId":"a","vmid":100},{"computeHostId":"b","vmid":200}]}`

func (api *templateAPI) register(t *testing.T) openapi.AdminTemplate {
	t.Helper()

	rec := api.call(t, "owner", http.MethodPost, "/admin/templates", registerBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register = %d %s", rec.Code, rec.Body)
	}

	var template openapi.AdminTemplate

	err := json.Unmarshal(rec.Body.Bytes(), &template)
	if err != nil {
		t.Fatal(err)
	}

	return template
}

func TestTemplateAdminHTTPFlow(t *testing.T) {
	t.Parallel()

	api := newTemplateAPI(t)

	created := api.register(t)
	if created.Id != "tpl-1" || created.Name != "Ubuntu" || !created.Enabled ||
		len(created.Sources) != 2 || created.Sources[0].ComputeHostId != "a" ||
		created.Sources[1].Vmid != 200 || created.CreatedAt.IsZero() {
		t.Fatalf("created = %+v", created)
	}

	path := "/admin/templates/" + created.Id

	rec := api.call(t, "owner", http.MethodPatch, path, `{"name":"Ubuntu 26.04","enabled":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch = %d %s", rec.Code, rec.Body)
	}

	var updated openapi.AdminTemplate

	err := json.Unmarshal(rec.Body.Bytes(), &updated)
	if err != nil || updated.Name != "Ubuntu 26.04" || updated.Enabled ||
		len(updated.Sources) != 2 {
		t.Fatalf("updated = %+v, err = %v", updated, err)
	}

	// 無効にしたものも貸し手の一覧には残る。
	rec = api.call(t, "owner", http.MethodGet, "/admin/templates", "")

	var list openapi.AdminTemplateList

	err = json.Unmarshal(rec.Body.Bytes(), &list)
	if rec.Code != http.StatusOK || err != nil || len(list.Items) != 1 || list.Items[0].Enabled {
		t.Fatalf("list = %d %s", rec.Code, rec.Body)
	}

	// 公開カタログには有効なものだけが出る。
	rec = api.call(t, "alice", http.MethodGet, "/catalog/templates", "")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "tpl-1") {
		t.Fatalf("catalog shows a disabled template: %d %s", rec.Code, rec.Body)
	}

	rec = api.call(t, "owner", http.MethodPatch, path, `{"enabled":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("enable = %d %s", rec.Code, rec.Body)
	}

	rec = api.call(t, "alice", http.MethodGet, "/catalog/templates", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name":"Ubuntu 26.04"`) {
		t.Fatalf("catalog after enable = %d %s", rec.Code, rec.Body)
	}
}

func TestTemplateAdminHTTPAuthorization(t *testing.T) {
	t.Parallel()

	for _, request := range []struct {
		name, method, path, body string
	}{
		{"list", http.MethodGet, "/admin/templates", ""},
		{"register", http.MethodPost, "/admin/templates", registerBody},
		{"update", http.MethodPatch, "/admin/templates/tpl-1", `{"enabled":false}`},
	} {
		t.Run(request.name, func(t *testing.T) {
			t.Parallel()

			api := newTemplateAPI(t)
			api.register(t)

			expectTemplateProblem(
				t,
				api.call(t, "", request.method, request.path, request.body),
				http.StatusUnauthorized,
				"auth.unauthenticated",
			)
			expectTemplateProblem(
				t,
				api.call(t, "alice", request.method, request.path, request.body),
				http.StatusForbidden,
				"auth.owner_required",
			)

			if !api.registry.items["tpl-1"].Enabled() || len(api.registry.items) != 1 {
				t.Fatal("a non-owner changed the registry")
			}
		})
	}
}

func TestTemplateAdminHTTPRejections(t *testing.T) {
	t.Parallel()

	api := newTemplateAPI(t)
	api.register(t)

	tests := []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{
			"source not found", http.MethodPost, "/admin/templates",
			`{"name":"x","sources":[{"computeHostId":"a","vmid":101}]}`,
			http.StatusUnprocessableEntity, "template.source_not_found",
		},
		{
			"unregistered host", http.MethodPost, "/admin/templates",
			`{"name":"x","sources":[{"computeHostId":"ghost","vmid":100}]}`,
			http.StatusUnprocessableEntity, "template.source_not_found",
		},
		{
			"duplicate host",
			http.MethodPost,
			"/admin/templates",
			`{"name":"x","sources":[{"computeHostId":"a","vmid":100},{"computeHostId":"a","vmid":101}]}`,
			http.StatusUnprocessableEntity,
			"template.duplicate_host",
		},
		{
			"no sources", http.MethodPost, "/admin/templates",
			`{"name":"x","sources":[]}`,
			http.StatusUnprocessableEntity, "template.no_sources",
		},
		{
			"low vmid", http.MethodPost, "/admin/templates",
			`{"name":"x","sources":[{"computeHostId":"a","vmid":99}]}`,
			http.StatusUnprocessableEntity, "template.invalid_source",
		},
		{
			"vmid above the Proxmox range", http.MethodPost, "/admin/templates",
			`{"name":"x","sources":[{"computeHostId":"a","vmid":1000000000}]}`,
			http.StatusUnprocessableEntity, "template.invalid_source",
		},
		{
			"long name",
			http.MethodPost,
			"/admin/templates",
			`{"name":"` + strings.Repeat(
				"x",
				65,
			) + `","sources":[{"computeHostId":"a","vmid":100}]}`,
			http.StatusUnprocessableEntity,
			"template.invalid_name",
		},
		{
			"blank name", http.MethodPost, "/admin/templates",
			`{"name":"  ","sources":[{"computeHostId":"a","vmid":100}]}`,
			http.StatusUnprocessableEntity, "template.invalid_name",
		},
		{
			"control character in name", http.MethodPost, "/admin/templates",
			`{"name":"Ubuntu\u0000","sources":[{"computeHostId":"a","vmid":100}]}`,
			http.StatusUnprocessableEntity, "template.invalid_name",
		},
		{
			"bidi override rename", http.MethodPatch, "/admin/templates/tpl-1",
			`{"name":"\u202eutnubU"}`, http.StatusUnprocessableEntity, "template.invalid_name",
		},
		{
			"unknown template", http.MethodPatch, "/admin/templates/missing",
			`{"enabled":false}`, http.StatusNotFound, "template.not_found",
		},
		{
			"empty patch", http.MethodPatch, "/admin/templates/tpl-1",
			`{}`, http.StatusUnprocessableEntity, "template.no_changes",
		},
		{
			"blank rename", http.MethodPatch, "/admin/templates/tpl-1",
			`{"name":" "}`, http.StatusUnprocessableEntity, "template.invalid_name",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			expectTemplateProblem(
				t,
				api.call(t, "owner", test.method, test.path, test.body),
				test.status,
				test.code,
			)
		})
	}
}

func TestTemplateAdminHTTPRejectsRegisteredSource(t *testing.T) {
	t.Parallel()

	api := newTemplateAPI(t)
	api.register(t)

	expectTemplateProblem(
		t,
		api.call(t, "owner", http.MethodPost, "/admin/templates", registerBody),
		http.StatusConflict,
		"template.source_registered",
	)

	if len(api.registry.items) != 1 {
		t.Fatalf("stored = %d", len(api.registry.items))
	}
}

func TestTemplateAdminHTTPUnwired(t *testing.T) {
	t.Parallel()

	api := newUnwiredTemplateAPI(t)

	expectTemplateProblem(
		t,
		api.call(t, "", http.MethodGet, "/admin/templates", ""),
		http.StatusUnauthorized,
		"auth.unauthenticated",
	)
	expectTemplateProblem(
		t,
		api.call(t, "alice", http.MethodGet, "/admin/templates", ""),
		http.StatusForbidden,
		"auth.owner_required",
	)

	for _, request := range []struct {
		name, method, path, body string
	}{
		{"list", http.MethodGet, "/admin/templates", ""},
		{"register", http.MethodPost, "/admin/templates", registerBody},
		{"update", http.MethodPatch, "/admin/templates/x", `{"enabled":false}`},
	} {
		t.Run(request.name, func(t *testing.T) {
			t.Parallel()

			expectTemplateProblem(
				t,
				api.call(t, "owner", request.method, request.path, request.body),
				http.StatusNotImplemented,
				"api.not_implemented",
			)
		})
	}
}

// 登録の本文の検証と、何も変えない変更の拒否は、未接続の 501 より先に動く。
func TestTemplateAdminHTTPUnwiredValidatesInputFirst(t *testing.T) {
	t.Parallel()

	api := newUnwiredTemplateAPI(t)

	for _, request := range []struct {
		name, method, path, body, code string
	}{
		{"empty name", http.MethodPost, "/admin/templates", `{"name":"","sources":[]}`, "template.invalid_name"},
		{
			"duplicate host",
			http.MethodPost,
			"/admin/templates",
			`{"name":"Linux","sources":[{"computeHostId":"h","vmid":100},{"computeHostId":"h","vmid":101}]}`,
			"template.duplicate_host",
		},
		{"no changes", http.MethodPatch, "/admin/templates/x", `{}`, "template.no_changes"},
	} {
		t.Run(request.name, func(t *testing.T) {
			t.Parallel()

			expectTemplateProblem(
				t,
				api.call(t, "owner", request.method, request.path, request.body),
				http.StatusUnprocessableEntity,
				request.code,
			)
		})
	}
}
