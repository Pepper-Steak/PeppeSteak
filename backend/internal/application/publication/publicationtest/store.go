// Package publicationtest は Web 公開の application・HTTP テスト用の fake を提供する。
// composition root の製品コードからは利用しない。
package publicationtest

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

// Store は Web 公開の登録先の fake。transaction はコピーに対して行い、成功したときだけ置き換える。
// 公開フィールドのテスト用設定は要求の開始前・終了後に行う。
type Store struct {
	mu        sync.Mutex
	Data      Tx
	Conflicts int
}

// Tx は1つの transaction から見える保存済みの値。
type Tx struct {
	Lendings   map[appactor.BorrowerReference]app.RegistrationLending
	Instances  map[string]app.RegistrationInstance
	Names      map[string]domain.NameClaim
	Receipts   map[[2]string]processmanager.Receipt
	Operations map[string]processmanager.OperationView
	Endpoints  map[domain.EndpointID]app.RemovalEndpoint
	seq        int
	// FailWrite は登録と取り下げの保存を ErrWrite で失敗させる。
	FailWrite bool
}

// NewStore は alice と組織 team が、公開名を1つ使える有効な貸出と VM を持つ状態を作る。
// old-vm は終わった貸出の VM、bob-vm は別の借り手の VM。
func NewStore(now time.Time) *Store {
	alice := appactor.BorrowerReference{UserID: "alice", OrganizationID: ""}
	team := appactor.BorrowerReference{UserID: "", OrganizationID: "team"}

	return &Store{
		mu: sync.Mutex{},
		Data: Tx{
			Lendings: map[appactor.BorrowerReference]app.RegistrationLending{
				alice: activeLending("alice-lease", alice, now),
				team:  activeLending("team-lease", team, now),
			},
			Instances: map[string]app.RegistrationInstance{
				"alice-vm": {Borrower: alice, LendingID: "alice-lease"},
				"team-vm":  {Borrower: team, LendingID: "team-lease"},
				"old-vm":   {Borrower: alice, LendingID: "old-lease"},
				"bob-vm": {
					Borrower:  appactor.BorrowerReference{UserID: "bob", OrganizationID: ""},
					LendingID: "alice-lease",
				},
			},
			Names:      make(map[string]domain.NameClaim),
			Receipts:   make(map[[2]string]processmanager.Receipt),
			Operations: make(map[string]processmanager.OperationView),
			Endpoints:  make(map[domain.EndpointID]app.RemovalEndpoint),
			seq:        0,
			FailWrite:  false,
		},
		Conflicts: 0,
	}
}

func activeLending(
	id string,
	borrower appactor.BorrowerReference,
	now time.Time,
) app.RegistrationLending {
	return app.RegistrationLending{
		ID:        id,
		Borrower:  borrower,
		Status:    "active",
		ExpiresAt: now.Add(time.Hour),
		Quota:     &domain.NameQuota{Limit: 1, Used: 0},
	}
}

// ErrWrite は FailWrite を設定したときに登録と取り下げの保存が返す失敗。
var ErrWrite = errors.New("publicationtest: write failure")

// Transact は同時要求を直列に実行する。Conflicts が残っていれば、Operation を足した
// transaction を ErrConcurrentUpdate で取り消す。
func (s *Store) Transact(
	_ context.Context,
	apply func(app.RegistrationTx) error,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx := s.Data
	tx.Lendings = maps.Clone(tx.Lendings)
	tx.Names = maps.Clone(tx.Names)
	tx.Receipts = maps.Clone(tx.Receipts)
	tx.Operations = maps.Clone(tx.Operations)
	tx.Endpoints = maps.Clone(tx.Endpoints)

	err := apply(&tx)
	if err != nil {
		return err
	}

	if s.Conflicts > 0 && len(tx.Operations) > len(s.Data.Operations) {
		s.Conflicts--

		return app.ErrConcurrentUpdate
	}

	s.Data = tx

	return nil
}

// Lending は借り手の貸出を返す。
func (tx *Tx) Lending(
	_ context.Context,
	borrower appactor.BorrowerReference,
) (app.RegistrationLending, error) {
	lease, found := tx.Lendings[borrower]
	if !found {
		return lease, apperror.NotFound("lending.not_found")
	}

	return lease, nil
}

// LendingByID は ID で貸出を返す。
func (tx *Tx) LendingByID(
	_ context.Context,
	id string,
) (app.RegistrationLending, error) {
	for _, lease := range tx.Lendings {
		if lease.ID == id {
			return lease, nil
		}
	}

	return app.RegistrationLending{}, apperror.NotFound("lending.not_found")
}

// Endpoint は公開先を返す。
func (tx *Tx) Endpoint(
	_ context.Context,
	id domain.EndpointID,
) (app.RemovalEndpoint, error) {
	record, found := tx.Endpoints[id]
	if !found {
		return record, apperror.NotFound("endpoint.not_found")
	}

	return record, nil
}

// Instance は VM の借り手と貸出を返す。
func (tx *Tx) Instance(
	_ context.Context,
	id string,
) (app.RegistrationInstance, error) {
	instance, found := tx.Instances[id]
	if !found {
		return instance, apperror.NotFound("instance.not_found")
	}

	return instance, nil
}

// Name は公開名の確保の状態を返す。確保がなければ空の値を返す。
func (tx *Tx) Name(_ context.Context, label string) (domain.NameClaim, error) {
	return tx.Names[label], nil
}

// FindReceipt は依頼者と依頼キーの組で受付記録を引く。
func (tx *Tx) FindReceipt(
	_ context.Context,
	actor, key string,
) (processmanager.Receipt, bool, error) {
	receipt, found := tx.Receipts[[2]string{actor, key}]

	return receipt, found, nil
}

// FindOperation は Operation を ID で引く。
func (tx *Tx) FindOperation(
	_ context.Context,
	id string,
) (processmanager.OperationView, bool, error) {
	operation, found := tx.Operations[id]

	return operation, found, nil
}

// NewID は種類ごとに連番の ID を返す。
func (tx *Tx) NewID(kind string) string {
	tx.seq++

	return fmt.Sprintf("%s-%d", kind, tx.seq)
}

// Register は公開名の確保と公開先を保存し、必要なら貸出の公開名の枠を1つ使う。
func (tx *Tx) Register(
	_ context.Context,
	registration *app.Registration,
) error {
	endpoint := registration.Endpoint.Snapshot()
	lendingID := tx.Instances[endpoint.InstanceID].LendingID

	claim, err := domain.RestoreNameClaim(registration.Name, lendingID, time.Time{})
	if err != nil {
		return err
	}

	tx.Names[registration.Name.Name()] = claim
	tx.Endpoints[endpoint.ID] = app.RemovalEndpoint{
		Endpoint:  registration.Endpoint,
		Borrower:  tx.Instances[endpoint.InstanceID].Borrower,
		LendingID: lendingID,
	}

	if registration.ReserveQuota {
		tx.reserveName(lendingID)
	}

	if tx.FailWrite {
		return ErrWrite
	}

	return nil
}

// ScheduleRemoval は取り下げを始めた公開先を保存する。
func (tx *Tx) ScheduleRemoval(
	_ context.Context,
	removal *app.EndpointRemoval,
) error {
	id := removal.Endpoint.Snapshot().ID
	record := tx.Endpoints[id]
	record.Endpoint = removal.Endpoint
	tx.Endpoints[id] = record

	if tx.FailWrite {
		return ErrWrite
	}

	return nil
}

// AddReceipt は受付記録と Operation を保存する。
func (tx *Tx) AddReceipt(
	_ context.Context,
	receipt *processmanager.Receipt,
) error {
	tx.Operations[receipt.Operation.ID] = receipt.Operation
	tx.Receipts[[2]string{receipt.ActorID, receipt.Key}] = *receipt

	return nil
}

func (tx *Tx) reserveName(lendingID string) {
	for borrower, lease := range tx.Lendings {
		if lease.ID != lendingID {
			continue
		}

		quota := *lease.Quota
		quota.Used++
		lease.Quota = &quota
		tx.Lendings[borrower] = lease

		return
	}
}

// Access は借り手と貸し手の確認の fake。alice は MemberUntil まで組織 team の一員で、owner が貸し手。
type Access struct {
	MemberUntil time.Time
}

// ActingBorrower は本人か、所属が有効な組織を返す。それ以外は 404 にする。
func (a *Access) ActingBorrower(
	_ context.Context,
	userID, borrowerID string,
	now time.Time,
) (appactor.BorrowerReference, error) {
	if userID == borrowerID {
		return appactor.BorrowerReference{UserID: userID, OrganizationID: ""}, nil
	}

	if userID == "alice" && borrowerID == "team" && now.Before(a.MemberUntil) {
		return appactor.BorrowerReference{UserID: "", OrganizationID: borrowerID}, nil
	}

	return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
}

// IsLender は owner だけを貸し手とみなす。
func (*Access) IsLender(
	_ context.Context,
	caller appactor.Principal,
) (bool, error) {
	return caller.UserID == "owner", nil
}

// ConfirmRegistration は登録の Operation が終わり、公開先の DNS・経路・TLS が整った状態にする。
func (s *Store) ConfirmRegistration(id domain.EndpointID, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	record := s.Data.Endpoints[id]
	snapshot := record.Endpoint.Snapshot()
	snapshot.ActiveOperationID = ""
	snapshot.DNS, snapshot.Route, snapshot.TLS = domain.Ready, domain.Ready, domain.Ready
	snapshot.ObservedAt = now

	endpoint, err := domain.RestoreEndpoint(&snapshot)
	if err != nil {
		return err
	}

	record.Endpoint = endpoint
	s.Data.Endpoints[id] = record

	return nil
}
