package lendingtest

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// HostStore はコピーで transaction を実行し、成功時だけ置き換える提供ホストの fake。
// 公開フィールドのテスト用設定は要求の開始前・終了後に行う。
type HostStore struct {
	mu           sync.Mutex
	Hosts        map[domain.HostID]domain.ComputeHost
	Allocations  map[domain.HostID]domain.HostResources
	Observations map[domain.HostID]domain.HostObservation
	// BeforeSave は Save が版を照合する直前に1回だけ呼ばれ、別の transaction による
	// 同時の予約を再現する。呼ばれた後は nil になる。transaction 中なので Reserve を使う。
	BeforeSave func()
	Failure    error
}

// NewHostStore は空の保存先を作る。
func NewHostStore() *HostStore {
	return &HostStore{
		mu:           sync.Mutex{},
		Hosts:        map[domain.HostID]domain.ComputeHost{},
		Allocations:  map[domain.HostID]domain.HostResources{},
		Observations: map[domain.HostID]domain.HostObservation{},
		BeforeSave:   nil,
		Failure:      nil,
	}
}

// Reserve は同時の予約を再現する。割当を増やし、ホストの版を1つ進める。
// 保存済みの値を直接書き換えるので、BeforeSave の中か要求の外で呼ぶ。
func (s *HostStore) Reserve(id domain.HostID, amount domain.HostResources) error {
	host, found := s.Hosts[id]
	if !found {
		return domain.ErrHostNotFound
	}

	current := s.Allocations[id]

	total, err := domain.NewHostResources(
		current.CPUCores()+amount.CPUCores(),
		current.MemoryMiB()+amount.MemoryMiB(),
		current.StorageGiB()+amount.StorageGiB(),
	)
	if err != nil {
		return fmt.Errorf("add reservation: %w", err)
	}

	bumped, err := domain.RestoreHost(
		host.ID(), host.Name(), host.Capacity(), host.InMaintenance(), host.Version()+1,
	)
	if err != nil {
		return fmt.Errorf("bump version: %w", err)
	}

	s.Hosts[id] = bumped
	s.Allocations[id] = total

	return nil
}

type hostTransaction struct {
	store *HostStore
	hosts map[domain.HostID]domain.ComputeHost
}

// Transact は同時要求を直列に実行し、途中失敗をロールバックする。
func (s *HostStore) Transact(ctx context.Context, fn func(app.HostTransaction) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if ctx.Err() != nil {
		return fmt.Errorf("fake transaction: %w", ctx.Err())
	}

	if s.Failure != nil {
		return s.Failure
	}

	tx := &hostTransaction{store: s, hosts: maps.Clone(s.Hosts)}

	err := fn(tx)
	if err != nil {
		return err
	}

	s.Hosts = tx.hosts

	return nil
}

func (tx *hostTransaction) List(context.Context) ([]domain.ComputeHost, error) {
	hosts := slices.Collect(maps.Values(tx.hosts))
	slices.SortFunc(hosts, func(a, b domain.ComputeHost) int {
		return compareHostIDs(a.ID(), b.ID())
	})

	return hosts, nil
}

func compareHostIDs(a, b domain.HostID) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func (tx *hostTransaction) Find(_ context.Context, id domain.HostID) (domain.ComputeHost, error) {
	host, found := tx.hosts[id]
	if !found {
		return domain.ComputeHost{}, domain.ErrHostNotFound
	}

	return host, nil
}

func (tx *hostTransaction) Allocated(
	_ context.Context,
	id domain.HostID,
) (domain.HostResources, error) {
	return tx.store.Allocations[id], nil
}

func (tx *hostTransaction) Observation(
	_ context.Context,
	id domain.HostID,
) (domain.HostObservation, bool, error) {
	observation, found := tx.store.Observations[id]

	return observation, found, nil
}

func (tx *hostTransaction) Save(_ context.Context, host domain.ComputeHost) error {
	if hook := tx.store.BeforeSave; hook != nil {
		tx.store.BeforeSave = nil

		hook()
	}

	if tx.store.Hosts[host.ID()].Version() != host.Version() {
		return domain.ErrVersionConflict
	}

	stored, err := domain.RestoreHost(
		host.ID(), host.Name(), host.Capacity(), host.InMaintenance(), host.Version()+1,
	)
	if err != nil {
		return fmt.Errorf("restore saved host: %w", err)
	}

	tx.hosts[host.ID()] = stored

	return nil
}
