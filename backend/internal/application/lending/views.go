package lending

import (
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// ResourcesView は HTTP に渡す資源量の DTO。
type ResourcesView struct {
	CPUCores        int
	MemoryMiB       int
	StorageGiB      int
	InstanceCount   int
	PublicNameCount int
}

// BorrowerView は借り手への参照。
// Kind は identity.BorrowerKindUser か identity.BorrowerKindOrganization。
type BorrowerView struct {
	Kind string
	ID   string
}

// View は貸出と使用量の読み取り結果。
type View struct {
	ID        string
	Borrower  BorrowerView
	Status    string
	ExpiresAt time.Time
	Limits    ResourcesView
	Usage     ResourcesView
}

// CreateCommand は貸し手が指定する作成内容。呼び出し元は Principal から取得する。
type CreateCommand struct {
	Borrower  BorrowerView
	ExpiresAt time.Time
	Limits    ResourcesView
}

func resourcesView(resources domain.Resources) ResourcesView {
	return ResourcesView{
		CPUCores: resources.CPUCores(), MemoryMiB: resources.MemoryMiB(),
		StorageGiB: resources.StorageGiB(), InstanceCount: resources.InstanceCount(),
		PublicNameCount: resources.PublicNameCount(),
	}
}

func borrowerView(borrower domain.Borrower) BorrowerView {
	kind := identity.BorrowerKindUser
	if borrower.OrganizationID() != "" {
		kind = identity.BorrowerKindOrganization
	}

	return BorrowerView{Kind: kind, ID: borrower.ID()}
}

func lendingView(lending domain.Lending, usage domain.Resources) View {
	return View{
		ID: string(lending.ID()), Borrower: borrowerView(lending.Borrower()),
		Status: lending.Status().String(), ExpiresAt: lending.ExpiresAt(),
		Limits: resourcesView(lending.Limits()), Usage: resourcesView(usage),
	}
}
