// Package lending は OpenAPI の型と貸出ユースケースの DTO を変換する。
package lending

import (
	"context"
	"net/url"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// Handler は貸出 API を application へ転送する。
type Handler struct {
	service *app.Service
}

// NewHandler は貸出ハンドラーを作る。保存 adapter の接続前は nil により 501 を返す。
func NewHandler(service *app.Service) *Handler { return &Handler{service: service} }

// GetBorrowerLending は呼び出し元が操作できる借り手の未終了貸出を返す。
func (h *Handler) GetBorrowerLending(
	ctx context.Context,
	request openapi.GetBorrowerLendingRequestObject,
) (openapi.GetBorrowerLendingResponseObject, error) {
	caller, err := h.caller(ctx)
	if err != nil {
		return nil, err
	}

	view, err := h.service.GetForBorrower(ctx, caller, request.BorrowerId)
	if err != nil {
		return nil, err
	}

	return openapi.GetBorrowerLending200JSONResponse(toLending(&view)), nil
}

// AdminListLendings は貸し手の貸出一覧を返す。
func (h *Handler) AdminListLendings(
	ctx context.Context,
	_ openapi.AdminListLendingsRequestObject,
) (openapi.AdminListLendingsResponseObject, error) {
	caller, err := h.caller(ctx)
	if err != nil {
		return nil, err
	}

	views, err := h.service.List(ctx, caller)
	if err != nil {
		return nil, err
	}

	items := make([]openapi.Lending, 0, len(views))
	for index := range views {
		items = append(items, toLending(&views[index]))
	}

	return openapi.AdminListLendings200JSONResponse{Items: items}, nil
}

// AdminGetLending は貸出の詳細を返す。
func (h *Handler) AdminGetLending(
	ctx context.Context,
	request openapi.AdminGetLendingRequestObject,
) (openapi.AdminGetLendingResponseObject, error) {
	caller, err := h.caller(ctx)
	if err != nil {
		return nil, err
	}

	view, err := h.service.Get(ctx, caller, request.LendingId)
	if err != nil {
		return nil, err
	}

	return openapi.AdminGetLending200JSONResponse(toLending(&view)), nil
}

// AdminCreateLending は作成した貸出を 201 で返す。
func (h *Handler) AdminCreateLending(
	ctx context.Context,
	request openapi.AdminCreateLendingRequestObject,
) (openapi.AdminCreateLendingResponseObject, error) {
	caller, err := h.caller(ctx)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, apperror.Invalid("body", "request.body_required", "request body is required")
	}

	view, err := h.service.Create(ctx, caller, app.CreateCommand{
		Borrower: app.BorrowerData{
			Kind: string(request.Body.Borrower.Kind),
			ID:   request.Body.Borrower.Id,
		},
		ExpiresAt: request.Body.ExpiresAt,
		Limits: app.ResourcesData{
			CPUCores:        request.Body.Limits.CpuCores,
			MemoryMiB:       request.Body.Limits.MemoryMiB,
			StorageGiB:      request.Body.Limits.StorageGiB,
			InstanceCount:   request.Body.Limits.InstanceCount,
			PublicNameCount: request.Body.Limits.PublicNameCount,
		},
	})
	if err != nil {
		return nil, err
	}

	return openapi.AdminCreateLending201JSONResponse(toLending(&view)), nil
}

// AdminPauseLending は一時停止の受付と Location を 202 で返す。
func (h *Handler) AdminPauseLending(
	ctx context.Context,
	request openapi.AdminPauseLendingRequestObject,
) (openapi.AdminPauseLendingResponseObject, error) {
	accepted, err := h.change(ctx, request.LendingId, request.Params.IdempotencyKey, app.Pause)
	if err != nil {
		return nil, err
	}

	return openapi.AdminPauseLending202JSONResponse{AcceptedJSONResponse: accepted}, nil
}

// AdminResumeLending は再開の受付と Location を 202 で返す。
func (h *Handler) AdminResumeLending(
	ctx context.Context,
	request openapi.AdminResumeLendingRequestObject,
) (openapi.AdminResumeLendingResponseObject, error) {
	accepted, err := h.change(ctx, request.LendingId, request.Params.IdempotencyKey, app.Resume)
	if err != nil {
		return nil, err
	}

	return openapi.AdminResumeLending202JSONResponse{AcceptedJSONResponse: accepted}, nil
}

// AdminTerminateLending は終了の受付と Location を 202 で返す。
func (h *Handler) AdminTerminateLending(
	ctx context.Context,
	request openapi.AdminTerminateLendingRequestObject,
) (openapi.AdminTerminateLendingResponseObject, error) {
	accepted, err := h.change(ctx, request.LendingId, request.Params.IdempotencyKey, app.Terminate)
	if err != nil {
		return nil, err
	}

	return openapi.AdminTerminateLending202JSONResponse{AcceptedJSONResponse: accepted}, nil
}

// GetOperation は Operation の借り手として操作できる利用者と貸し手に進み具合を返す。
func (h *Handler) GetOperation(
	ctx context.Context,
	request openapi.GetOperationRequestObject,
) (openapi.GetOperationResponseObject, error) {
	caller, err := h.caller(ctx)
	if err != nil {
		return nil, err
	}

	view, err := h.service.GetOperation(ctx, caller, request.OperationId)
	if err != nil {
		return nil, err
	}

	return openapi.GetOperation200JSONResponse(toOperation(&view)), nil
}

func (h *Handler) caller(ctx context.Context) (identity.Principal, error) {
	caller, err := identity.PrincipalFromContext(ctx)
	if err != nil {
		return identity.Principal{}, err
	}

	if h.service == nil {
		return identity.Principal{}, openapi.ErrNotImplemented
	}

	return caller, nil
}

func (h *Handler) change(
	ctx context.Context,
	id, key string,
	action app.Action,
) (openapi.AcceptedJSONResponse, error) {
	caller, err := h.caller(ctx)
	if err != nil {
		return openapi.AcceptedJSONResponse{}, err
	}

	view, err := h.service.Change(ctx, caller, id, key, action)
	if err != nil {
		return openapi.AcceptedJSONResponse{}, err
	}

	location := "/api/v1/operations/" + url.PathEscape(view.ID)

	return openapi.AcceptedJSONResponse{
		Headers: openapi.AcceptedResponseHeaders{Location: &location},
		Body:    toOperation(&view),
	}, nil
}

func toOperation(view *app.OperationView) openapi.Operation {
	steps := make([]openapi.OperationStep, 0, len(view.Steps))
	for _, step := range view.Steps {
		steps = append(steps, openapi.OperationStep{
			Name:   openapi.OperationStepName(step.Name),
			Status: openapi.OperationStepStatus(step.Status),
		})
	}

	var requestedBy *string
	if view.RequestedBy != "" {
		requestedBy = &view.RequestedBy
	}

	return openapi.Operation{
		Id:   view.ID,
		Kind: openapi.OperationKind(view.Kind),
		Target: openapi.OperationTarget{
			Type: openapi.OperationTargetType(view.TargetType),
			Id:   view.TargetID,
		},
		Borrower:    toBorrowerRef(view.Borrower),
		LendingId:   view.LendingID,
		RequestedBy: requestedBy,
		Status:      openapi.OperationStatus(view.Status),
		Steps:       steps,
		Failure:     nil,
		CreatedAt:   view.CreatedAt,
		UpdatedAt:   view.UpdatedAt,
	}
}

func toBorrowerRef(borrower app.BorrowerData) openapi.BorrowerRef {
	return openapi.BorrowerRef{Kind: openapi.BorrowerKind(borrower.Kind), Id: borrower.ID}
}

func toLending(view *app.View) openapi.Lending {
	return openapi.Lending{
		Id:        view.ID,
		Borrower:  toBorrowerRef(view.Borrower),
		Status:    openapi.LendingStatus(view.Status),
		ExpiresAt: view.ExpiresAt,
		Limits: openapi.Quota{
			CpuCores: view.Limits.CPUCores, MemoryMiB: view.Limits.MemoryMiB,
			StorageGiB: view.Limits.StorageGiB, InstanceCount: view.Limits.InstanceCount,
			PublicNameCount: view.Limits.PublicNameCount,
		},
		Usage: openapi.ResourceUsage{
			CpuCores: view.Usage.CPUCores, MemoryMiB: view.Usage.MemoryMiB,
			StorageGiB: view.Usage.StorageGiB, InstanceCount: view.Usage.InstanceCount,
			PublicNameCount: view.Usage.PublicNameCount,
		},
	}
}
