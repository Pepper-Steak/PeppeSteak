// Package computetest は compute の application・HTTP テスト用の fake を提供する。
// composition root の製品コードからは利用しない。
package computetest

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

// 既定の貸出・サイズ・ホストの空き。VM を1台だけ作れる。
const (
	defaultMemoryMiB  = 512
	defaultStorageGiB = 4
)

// ErrWrite は FailReceipt を設定したときに受付記録の保存が返す失敗。
var ErrWrite = errors.New("computetest: write failure")

// Store は VM を1台だけ持つ保存先の fake。transaction はコピーに対して行い、成功したときだけ置き換える。
// 公開フィールドのテスト用設定は要求の開始前・終了後に行う。
type Store struct {
	mu   sync.Mutex
	Data Tx
	// Conflicts は、成功した transaction を ErrConcurrentUpdate で取り消す残りの回数。
	Conflicts int
}

// Tx は1つの transaction から見える保存済みの値。
type Tx struct {
	CallerScope app.Scope
	ActiveLease app.Lease
	SizeOffer   app.Offer
	VM          domain.Snapshot
	Receipts    map[[2]string]processmanager.Receipt
	Operations  map[string]processmanager.OperationView
	// Keys は作成の Operation に保存した公開鍵。
	Keys []string
	// Reserved は割当台帳に予約した回数。
	Reserved int
	seq      int
	// FailReceipt は受付記録の保存を ErrWrite で失敗させる。
	FailReceipt bool
	// NoKeys は利用者が公開鍵を登録していない状態にする。
	NoKeys bool
	// ReadError は Operation の読み取りが返す失敗。
	ReadError error
}

// NewStore は組織 team の alice・bob が、有効な貸出で VM を1台作れる状態を作る。
func NewStore(now time.Time) *Store {
	resources := app.Resources{
		Cores:      1,
		MemoryMiB:  defaultMemoryMiB,
		StorageGiB: defaultStorageGiB,
		Instances:  1,
	}

	// ID のない snapshot は、VM をまだ作っていないことを表す。
	var notCreated domain.Snapshot

	return &Store{
		mu: sync.Mutex{},
		Data: Tx{
			CallerScope: app.Scope{
				Borrower: processmanager.BorrowerData{Kind: "organization", ID: "team"},
				Members:  []string{"alice", "bob"},
			},
			ActiveLease: app.Lease{
				ID:        "lease",
				Status:    "active",
				ExpiresAt: now.Add(time.Hour),
				Free:      resources,
				SpareIPs:  nil,
				FreeIPs:   []string{"192.0.2.10"},
			},
			SizeOffer: app.Offer{
				Enabled: true,
				Size:    resources,
				Hosts: []app.Host{
					{
						ID: "host",
						Free: lending.HostCapacity{
							Cores:      resources.Cores,
							MemoryMiB:  resources.MemoryMiB,
							StorageGiB: resources.StorageGiB,
						},
						Maintenance: false,
						Unreachable: false,
					},
				},
			},
			VM:          notCreated,
			Receipts:    make(map[[2]string]processmanager.Receipt),
			Operations:  make(map[string]processmanager.OperationView),
			Keys:        nil,
			Reserved:    0,
			seq:         0,
			FailReceipt: false,
			NoKeys:      false,
			ReadError:   nil,
		},
		Conflicts: 0,
	}
}

// Transact は同時要求を直列に実行し、失敗したときは変更を捨てる。
func (s *Store) Transact(_ context.Context, fn func(app.Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx := s.Data
	tx.Receipts = maps.Clone(tx.Receipts)
	tx.Operations = maps.Clone(tx.Operations)

	err := fn(&tx)
	if err != nil {
		return err
	}

	if s.Conflicts > 0 {
		s.Conflicts--

		return app.ErrConcurrentUpdate
	}

	s.Data = tx

	return nil
}

// Scope は呼び出し元によらず CallerScope を返す。
func (s *Tx) Scope(
	context.Context,
	string,
	time.Time,
) (app.Scope, error) {
	return s.CallerScope, nil
}

// Lease は借り手によらず ActiveLease を返す。
func (s *Tx) Lease(context.Context, string, string) (app.Lease, error) { return s.ActiveLease, nil }

// Instance は保存した VM だけを返す。
func (s *Tx) Instance(_ context.Context, id string) (domain.Snapshot, error) {
	if id != s.VM.ID {
		return domain.Snapshot{}, apperror.NotFound("instance.not_found")
	}

	return s.VM, nil
}

// Offer はテンプレートとサイズによらず SizeOffer を返す。
func (s *Tx) Offer(context.Context, string, string) (app.Offer, error) { return s.SizeOffer, nil }

// PublicKeys は利用者ごとに1本の公開鍵を返す。
func (s *Tx) PublicKeys(_ context.Context, id string) ([]string, error) {
	if s.NoKeys {
		return nil, nil
	}

	return []string{id + "-key"}, nil
}

// Reserve は予約の回数を数え、空きの台数を1減らす。
func (s *Tx) Reserve(_ context.Context, _, _ string, _ lending.Reservation) error {
	s.Reserved++
	s.ActiveLease.Free.Instances--

	return nil
}

// Save は VM を置き換える。
func (s *Tx) Save(_ context.Context, state *domain.Snapshot) error {
	s.VM = *state

	return nil
}

// FindReceipt は依頼者と依頼キーの組で受付記録を引く。
func (s *Tx) FindReceipt(
	_ context.Context,
	actor, key string,
) (processmanager.Receipt, bool, error) {
	receipt, found := s.Receipts[[2]string{actor, key}]

	return receipt, found, nil
}

// Operation は ReadError を設定していればそれを返す。
func (s *Tx) Operation(_ context.Context, id string) (processmanager.OperationView, bool, error) {
	operation, found := s.Operations[id]

	return operation, found, s.ReadError
}

// CancelCreation は作成の Operation を取り消し済みにする。
func (s *Tx) CancelCreation(_ context.Context, id string, now time.Time) error {
	operation := s.Operations[id]
	operation.Status = "canceled"
	operation.UpdatedAt = now
	s.Operations[id] = operation

	return nil
}

// AddReceipt は受付記録と Operation を保存する。
func (s *Tx) AddReceipt(_ context.Context, receipt *processmanager.Receipt) error {
	if s.FailReceipt {
		return ErrWrite
	}

	s.Receipts[[2]string{receipt.ActorID, receipt.Key}] = *receipt
	s.Operations[receipt.Operation.ID] = receipt.Operation

	return nil
}

// SaveOperationKeys は作成の Operation の公開鍵だけを残す。
func (s *Tx) SaveOperationKeys(_ context.Context, operationID string, keys []string) error {
	if s.Operations[operationID].Kind == app.Create {
		s.Keys = keys
	}

	return nil
}

// NewID は種類ごとに連番の ID を返す。
func (s *Tx) NewID(kind string) string {
	s.seq++

	return fmt.Sprintf("%s-%d", kind, s.seq)
}

// Access は owner を貸し手とし、MemberUntil より前の alice・bob を組織 team のメンバーとみなす。
type Access struct {
	MemberUntil time.Time
}

// IsLender は owner だけを貸し手とみなす。
func (*Access) IsLender(_ context.Context, caller appactor.Principal) (bool, error) {
	return caller.UserID == "owner", nil
}

// ActingBorrower は本人か、所属が有効な組織 team の借り手だけを返す。
func (a *Access) ActingBorrower(
	_ context.Context,
	userID, borrowerID string,
	now time.Time,
) (appactor.BorrowerReference, error) {
	if userID == borrowerID {
		return appactor.BorrowerReference{UserID: userID, OrganizationID: ""}, nil
	}

	if (userID == "alice" || userID == "bob") && borrowerID == "team" && now.Before(a.MemberUntil) {
		return appactor.BorrowerReference{UserID: "", OrganizationID: borrowerID}, nil
	}

	return appactor.BorrowerReference{}, apperror.NotFound(apperror.CodeBorrowerNotFound)
}
