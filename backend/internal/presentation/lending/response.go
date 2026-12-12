package lending

import (
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	appoperations "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
)

// AcceptedOperation は非同期操作の受付結果と照会先を返す。
func AcceptedOperation(view *appoperations.OperationView) openapi.AcceptedJSONResponse {
	return processmanager.AcceptedOperation(view)
}

// OperationDTO は操作の状態を OpenAPI の応答型に変換する。
func OperationDTO(view *appoperations.OperationView) openapi.Operation {
	return processmanager.OperationDTO(view)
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
