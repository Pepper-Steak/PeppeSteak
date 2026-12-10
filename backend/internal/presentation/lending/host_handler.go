package lending

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// HostHandler は提供ホスト API を application へ転送する。
type HostHandler struct {
	service *app.HostService
}

// NewHostHandler は提供ホストのハンドラーを作る。保存 adapter の接続前は nil により 501 を返す。
func NewHostHandler(service *app.HostService) *HostHandler { return &HostHandler{service: service} }

// AdminListComputeHosts は提供ホストの容量・割当・状態を返す。
func (h *HostHandler) AdminListComputeHosts(
	ctx context.Context,
	_ openapi.AdminListComputeHostsRequestObject,
) (openapi.AdminListComputeHostsResponseObject, error) {
	caller, err := h.caller(ctx)
	if err != nil {
		return nil, err
	}

	views, err := h.service.List(ctx, caller)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.ComputeHost, 0, len(views))
	for index := range views {
		items = append(items, toComputeHost(&views[index]))
	}

	return openapi.AdminListComputeHosts200JSONResponse{Items: items}, nil
}

// AdminUpdateComputeHost は貸出容量・保守中を変更した提供ホストを 200 で返す。
func (h *HostHandler) AdminUpdateComputeHost(
	ctx context.Context,
	request openapi.AdminUpdateComputeHostRequestObject,
) (openapi.AdminUpdateComputeHostResponseObject, error) {
	caller, err := h.caller(ctx)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, apperror.Invalid("body", "request.body_required", "request body is required")
	}

	command := app.UpdateHostCommand{Capacity: nil, Maintenance: request.Body.Maintenance}
	if capacity := request.Body.Capacity; capacity != nil {
		command.Capacity = &app.HostResourcesData{
			CPUCores:   capacity.CpuCores,
			MemoryMiB:  capacity.MemoryMiB,
			StorageGiB: capacity.StorageGiB,
		}
	}

	view, err := h.service.Update(ctx, caller, request.ComputeHostId, command)
	if err != nil {
		return nil, err
	}

	return openapi.AdminUpdateComputeHost200JSONResponse(toComputeHost(&view)), nil
}

func (h *HostHandler) caller(ctx context.Context) (identity.Principal, error) {
	caller, err := identity.PrincipalFromContext(ctx)
	if err != nil {
		return identity.Principal{}, err
	}

	if h == nil || h.service == nil {
		return identity.Principal{}, openapi.ErrNotImplemented
	}

	return caller, nil
}

func toComputeHost(view *app.HostView) openapi.ComputeHost {
	var storage *float32

	if view.StorageUsagePercent != nil {
		value := float32(*view.StorageUsagePercent)
		storage = &value
	}

	return openapi.ComputeHost{
		Id:                        view.ID,
		Name:                      view.Name,
		Status:                    openapi.ComputeHostStatus(view.Status),
		Capacity:                  toComputeResources(view.Capacity),
		Allocated:                 toComputeResources(view.Allocated),
		StorageUsagePercent:       storage,
		DatacenterFirewallEnabled: view.FirewallEnabled,
		ObservedAt:                view.ObservedAt,
	}
}

func toComputeResources(data app.HostResourcesData) openapi.ComputeResources {
	return openapi.ComputeResources{
		CpuCores:   data.CPUCores,
		MemoryMiB:  data.MemoryMiB,
		StorageGiB: data.StorageGiB,
	}
}
