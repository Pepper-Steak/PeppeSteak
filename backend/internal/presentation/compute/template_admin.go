package compute

import (
	"context"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/payload"
)

// TemplateAdminHandler はテンプレート管理 API を application へ転送する。
type TemplateAdminHandler struct{ service *app.TemplateAdmin }

// NewTemplateAdminHandler は service を受け取る。保存先や Proxmox の読み取りが未接続なら、
// service に渡した未接続の adapter が 501 を返す。
func NewTemplateAdminHandler(service *app.TemplateAdmin) *TemplateAdminHandler {
	return &TemplateAdminHandler{service: service}
}

// AdminListTemplates は無効にしたものを含む一覧を返す。
func (h *TemplateAdminHandler) AdminListTemplates(
	ctx context.Context,
	_ openapi.AdminListTemplatesRequestObject,
) (openapi.AdminListTemplatesResponseObject, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	views, err := h.service.List(ctx, caller)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.AdminTemplate, 0, len(views))
	for index := range views {
		items = append(items, toAdminTemplate(&views[index]))
	}

	return openapi.AdminListTemplates200JSONResponse{Items: items}, nil
}

// AdminRegisterTemplate は登録したテンプレートを 201 で返す。
func (h *TemplateAdminHandler) AdminRegisterTemplate(
	ctx context.Context,
	request openapi.AdminRegisterTemplateRequestObject,
) (openapi.AdminRegisterTemplateResponseObject, error) {
	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	command := app.RegisterTemplateCommand{
		Name:    request.Body.Name,
		Sources: make([]app.TemplateSourceData, 0, len(request.Body.Sources)),
	}
	for _, source := range request.Body.Sources {
		command.Sources = append(
			command.Sources,
			app.TemplateSourceData{ComputeHostID: source.ComputeHostId, VMID: source.Vmid},
		)
	}

	view, err := h.service.Register(ctx, caller, &command)
	if err != nil {
		return nil, err
	}

	return openapi.AdminRegisterTemplate201JSONResponse(toAdminTemplate(&view)), nil
}

// AdminUpdateTemplate は変更後のテンプレートを 200 で返す。
func (h *TemplateAdminHandler) AdminUpdateTemplate(
	ctx context.Context,
	request openapi.AdminUpdateTemplateRequestObject,
) (openapi.AdminUpdateTemplateResponseObject, error) {
	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	view, err := h.service.Update(
		ctx,
		caller,
		request.TemplateId,
		app.UpdateTemplateCommand{Name: request.Body.Name, Enabled: request.Body.Enabled},
	)
	if err != nil {
		return nil, err
	}

	return openapi.AdminUpdateTemplate200JSONResponse(toAdminTemplate(&view)), nil
}

func toAdminTemplate(view *app.AdminTemplateView) openapi.AdminTemplate {
	sources := make([]openapi.TemplateSource, 0, len(view.Sources))
	for _, source := range view.Sources {
		sources = append(
			sources,
			openapi.TemplateSource{ComputeHostId: source.ComputeHostID, Vmid: source.VMID},
		)
	}

	return openapi.AdminTemplate{
		Id:        view.ID,
		Name:      view.Name,
		Enabled:   view.Enabled,
		Sources:   sources,
		CreatedAt: view.CreatedAt,
	}
}
