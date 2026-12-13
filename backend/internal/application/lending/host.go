package lending

import (
	"context"
	"errors"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/retry"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// HostResourcesData は提供ホストの容量と割当済みの入力と出力で使う資源量。
type HostResourcesData struct {
	CPUCores   int
	MemoryMiB  int
	StorageGiB int
}

// HostView は提供ホストの読み取り結果。観測がない項目は nil。
type HostView struct {
	ID                  string
	Name                string
	Status              string
	Capacity            HostResourcesData
	Allocated           HostResourcesData
	StorageUsagePercent *float64
	FirewallEnabled     *bool
	ObservedAt          *time.Time
}

// UpdateHostCommand は提供ホストの変更。nil の項目は変えない。
type UpdateHostCommand struct {
	Capacity    *HostResourcesData
	Maintenance *bool
}

// HostService は提供ホストの照会と、貸出容量・保守中の変更を貸し手に提供する。
type HostService struct {
	store  HostStore
	access identity.LendingAccess
	clock  Clock
	audit  appaudit.Logger
}

// NewHostService は保存・認可の port を受け取り、提供ホストの Service を作る。
func NewHostService(
	store HostStore,
	access identity.LendingAccess,
	clock Clock,
	audit appaudit.Logger,
) *HostService {
	return &HostService{store: store, access: access, clock: clock, audit: audit}
}

// List は貸し手へ提供ホストの容量・割当・状態を返す。
func (s *HostService) List(ctx context.Context, caller appactor.Principal) ([]HostView, error) {
	var result []HostView

	err := s.transact(ctx, caller, func(tx HostTransaction) error {
		hosts, err := tx.List(ctx)
		if err != nil {
			return err
		}

		result = make([]HostView, 0, len(hosts))
		for _, host := range hosts {
			view, readErr := readHostView(ctx, tx, host)
			if readErr != nil {
				return readErr
			}

			result = append(result, view)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

// Update は貸出容量と保守中を同期で変更する。指定した項目だけを変える。
// 容量は同じ transaction で読んだ割当済みと予約の合計を下回れない。
// 変更の成功は貸し手の操作として監査へ記録する。
func (s *HostService) Update(
	ctx context.Context,
	caller appactor.Principal,
	id string,
	command UpdateHostCommand,
) (HostView, error) {
	var result HostView

	err := s.transact(ctx, caller, func(tx HostTransaction) error {
		var txErr error

		result, txErr = updateHost(ctx, tx, id, command)

		return txErr
	})
	if err != nil {
		return HostView{}, err
	}

	appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
		Action: "compute_host.update",
		Target: id,
		Result: outcome.Success(),
		Reason: auditReasonNormal,
	})

	return result, nil
}

func updateHost(
	ctx context.Context,
	tx HostTransaction,
	id string,
	command UpdateHostCommand,
) (HostView, error) {
	if command.Capacity == nil && command.Maintenance == nil {
		return HostView{}, apperror.Invalid(
			"body",
			"compute_host.no_changes",
			"specify capacity or maintenance",
		)
	}

	host, err := tx.Find(ctx, domain.HostID(id))
	if err != nil {
		return HostView{}, err
	}

	if command.Capacity != nil {
		host, err = changeCapacity(ctx, tx, host, *command.Capacity)
		if err != nil {
			return HostView{}, err
		}
	}

	if command.Maintenance != nil {
		host = host.SetMaintenance(*command.Maintenance)
	}

	err = tx.Save(ctx, host)
	if err != nil {
		return HostView{}, err
	}

	return readHostView(ctx, tx, host)
}

func changeCapacity(
	ctx context.Context,
	tx HostTransaction,
	host domain.ComputeHost,
	data HostResourcesData,
) (domain.ComputeHost, error) {
	capacity, err := domain.NewHostResources(data.CPUCores, data.MemoryMiB, data.StorageGiB)
	if err != nil {
		return domain.ComputeHost{}, err
	}

	allocated, err := tx.Allocated(ctx, host.ID())
	if err != nil {
		return domain.ComputeHost{}, err
	}

	return host.ChangeCapacity(capacity, allocated)
}

func readHostView(
	ctx context.Context,
	tx HostTransaction,
	host domain.ComputeHost,
) (HostView, error) {
	allocated, err := tx.Allocated(ctx, host.ID())
	if err != nil {
		return HostView{}, err
	}

	observation, found, err := tx.Observation(ctx, host.ID())
	if err != nil {
		return HostView{}, err
	}

	view := HostView{
		ID:                  string(host.ID()),
		Name:                host.Name(),
		Status:              host.StatusFor(nil).String(),
		Capacity:            hostResourcesData(host.Capacity()),
		Allocated:           hostResourcesData(allocated),
		StorageUsagePercent: nil,
		FirewallEnabled:     nil,
		ObservedAt:          nil,
	}

	if found {
		view.Status = host.StatusFor(&observation).String()
		view.StorageUsagePercent = observation.StorageUsagePercent
		view.FirewallEnabled = observation.FirewallEnabled
		view.ObservedAt = &observation.ObservedAt
	}

	return view, nil
}

func hostResourcesData(resources domain.HostResources) HostResourcesData {
	return HostResourcesData{
		CPUCores:   resources.CPUCores(),
		MemoryMiB:  resources.MemoryMiB(),
		StorageGiB: resources.StorageGiB(),
	}
}

// transact は各試行で認可を終えてから transaction を開始する。版の競合は読み直して再試行する。
func (s *HostService) transact(
	ctx context.Context,
	caller appactor.Principal,
	fn func(HostTransaction) error,
) error {
	return retry.Run(domain.ErrVersionConflict, func() error {
		err := authorizeCaller(ctx, authorizer{
			access: s.access, clock: s.clock, audit: s.audit, target: "compute_host",
		}, caller, lenderRequired)
		if err != nil {
			return err
		}

		if s.store == nil {
			return apperror.NotImplemented("compute host persistence is unavailable")
		}

		err = s.store.Transact(ctx, fn)
		if errors.Is(err, domain.ErrVersionConflict) {
			return err
		}

		return toHostError(err)
	})
}

func toHostError(err error) error {
	ok, mapped := apperror.Convert(err, hostErrors)
	if ok {
		return mapped
	}

	return toError(err)
}

//nolint:gochecknoglobals // immutable domain-to-API error lookup table
var hostErrors = []apperror.Mapping{
	{
		Target:  domain.ErrHostNotFound,
		Kind:    apperror.KindNotFound,
		Code:    "compute_host.not_found",
		Field:   "",
		Message: "",
	},
	{
		Target:  domain.ErrInvalidHostResources,
		Kind:    apperror.KindInvalid,
		Code:    "compute_host.invalid_capacity",
		Field:   "capacity",
		Message: "capacity values must be zero or greater",
	},
	{
		Target:  domain.ErrCapacityBelowAllocated,
		Kind:    apperror.KindConflict,
		Code:    "compute_host.capacity_below_allocated",
		Field:   "",
		Message: "capacity is below the allocated and reserved total",
	},
}
