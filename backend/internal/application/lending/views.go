package lending

import (
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// IsActiveStatus is a lending application contract for other contexts that need the status meaning.
func IsActiveStatus(status string) bool { return status == domain.Active.String() }

// IsTerminatedStatus is a lending application contract for other contexts that need the status meaning.
func IsTerminatedStatus(status string) bool { return status == domain.Terminated.String() }

// CanAcceptWork is a lending application contract for other contexts that need to check a lending projection.
func CanAcceptWork(status string, expiresAt, now time.Time) bool {
	return IsActiveStatus(status) && now.Before(expiresAt)
}

// ResourcesData は貸出の入力と出力で使う資源量。
type ResourcesData struct {
	CPUCores        int
	MemoryMiB       int
	StorageGiB      int
	InstanceCount   int
	PublicNameCount int
}

// BorrowerData は貸出の入力と出力で使う借り手への参照。
// Kind は appactor.BorrowerKindUser か appactor.BorrowerKindOrganization。
type BorrowerData = processmanager.BorrowerData

// View は貸出と使用量の読み取り結果。
type View struct {
	ID        string
	Borrower  BorrowerData
	Status    string
	ExpiresAt time.Time
	Limits    ResourcesData
	Usage     ResourcesData
}

// CreateCommand は貸し手が指定する作成内容。呼び出し元は Principal から取得する。
type CreateCommand struct {
	Borrower  BorrowerData
	ExpiresAt time.Time
	Limits    ResourcesData
}

// UpdateCommand は貸し手が指定する変更内容。nil の項目は変更しない。
type UpdateCommand struct {
	ExpiresAt *time.Time
	Limits    *ResourcesData
}

func resourcesData(resources domain.Resources) ResourcesData {
	return ResourcesData{
		CPUCores:        resources.CPUCores(),
		MemoryMiB:       resources.MemoryMiB(),
		StorageGiB:      resources.StorageGiB(),
		InstanceCount:   resources.InstanceCount(),
		PublicNameCount: resources.PublicNameCount(),
	}
}

func borrowerData(borrower domain.Borrower) BorrowerData {
	kind := appactor.BorrowerKindUser
	if borrower.OrganizationID() != "" {
		kind = appactor.BorrowerKindOrganization
	}

	return BorrowerData{
		Kind: kind,
		ID:   borrower.ID(),
	}
}

func lendingView(lending domain.Lending, usage domain.Resources) View {
	return View{
		ID:        string(lending.ID()),
		Borrower:  borrowerData(lending.Borrower()),
		Status:    lending.Status().String(),
		ExpiresAt: lending.ExpiresAt(),
		Limits:    resourcesData(lending.Limits()),
		Usage:     resourcesData(usage),
	}
}
