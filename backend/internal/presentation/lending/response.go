package lending

import (
	"net/url"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

// AcceptedOperation は非同期操作の受付結果と照会先を返す。
func AcceptedOperation(view *app.OperationView) openapi.AcceptedJSONResponse {
	location := "/api/v1/operations/" + url.PathEscape(view.ID)

	return openapi.AcceptedJSONResponse{
		Headers: openapi.AcceptedResponseHeaders{Location: &location},
		Body:    OperationDTO(view),
	}
}

// OperationDTO は操作の状態を OpenAPI の応答型に変換する。
func OperationDTO(view *app.OperationView) openapi.Operation {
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

	var failure *openapi.OperationFailure
	if view.Failure != nil {
		failure = &openapi.OperationFailure{
			Step: openapi.OperationStepName(view.Failure.Step),
			Code: view.Failure.Code,
		}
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
		Failure:     failure,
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
			CpuCores:        view.Limits.CPUCores,
			MemoryMiB:       view.Limits.MemoryMiB,
			StorageGiB:      view.Limits.StorageGiB,
			InstanceCount:   view.Limits.InstanceCount,
			PublicNameCount: view.Limits.PublicNameCount,
		},
		Usage: openapi.ResourceUsage{
			CpuCores:        view.Usage.CPUCores,
			MemoryMiB:       view.Usage.MemoryMiB,
			StorageGiB:      view.Usage.StorageGiB,
			InstanceCount:   view.Usage.InstanceCount,
			PublicNameCount: view.Usage.PublicNameCount,
		},
	}
}
