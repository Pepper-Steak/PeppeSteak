// Package lendingtest は貸出の application・HTTP テスト用の fake を提供する。
// composition root の製品コードからは利用しない。
package lendingtest

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// Store はコピーで transaction を実行し、成功時だけ置き換える fake。
// 公開フィールドのテスト用設定は要求の開始前・終了後に行う。
type Store struct {
	mu           sync.Mutex
	Lendings     map[domain.ID]domain.Lending
	Receipts     map[[2]string]processmanager.Receipt
	Busy         map[domain.ID]bool
	Usages       map[domain.ID]domain.Resources
	FailAt       string
	Failure      error
	FailuresLeft int
	OnFailure    func()
}

// NewStore は空の保存先を作る。
func NewStore() *Store {
	return &Store{
		mu: sync.Mutex{}, Lendings: map[domain.ID]domain.Lending{},
		Receipts: map[[2]string]processmanager.Receipt{}, Busy: map[domain.ID]bool{},
		Usages: map[domain.ID]domain.Resources{}, FailAt: "", Failure: nil,
		FailuresLeft: 0, OnFailure: nil,
	}
}

type transaction struct {
	store    *Store
	lendings map[domain.ID]domain.Lending
	receipts map[[2]string]processmanager.Receipt
	busy     map[domain.ID]bool
}

// Transact は同時要求を直列に実行し、途中失敗をロールバックする。
func (s *Store) Transact(ctx context.Context, fn func(app.Transaction) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if ctx.Err() != nil {
		return fmt.Errorf("fake transaction: %w", ctx.Err())
	}

	tx := &transaction{
		store:    s,
		lendings: maps.Clone(s.Lendings),
		receipts: maps.Clone(s.Receipts),
		busy:     maps.Clone(s.Busy),
	}

	err := fn(tx)
	if err != nil {
		return err
	}

	err = s.fail("commit")
	if err != nil {
		return err
	}

	s.Lendings, s.Receipts, s.Busy = tx.lendings, tx.receipts, tx.busy

	return nil
}

func (s *Store) fail(stage string) error {
	if s.FailAt != stage || s.FailuresLeft == 0 {
		return nil
	}

	s.FailuresLeft--
	if s.OnFailure != nil {
		s.OnFailure()
	}

	return s.Failure
}

func (tx *transaction) List(context.Context) ([]domain.Lending, error) {
	return slices.Collect(maps.Values(tx.lendings)), tx.store.fail("list")
}

func (tx *transaction) Find(_ context.Context, id domain.ID) (domain.Lending, error) {
	err := tx.store.fail("find")
	if err != nil {
		return domain.Lending{}, err
	}

	lending, found := tx.lendings[id]
	if !found {
		return domain.Lending{}, domain.ErrNotFound
	}

	return lending, nil
}

func (tx *transaction) Add(_ context.Context, lending domain.Lending) error {
	err := tx.store.fail("add")
	if err != nil {
		return err
	}

	if _, exists := tx.lendings[lending.ID()]; exists {
		return domain.ErrVersionConflict
	}

	for _, existing := range tx.lendings {
		if existing.IsOpenFor(lending.Borrower()) {
			return domain.ErrDuplicate
		}
	}

	tx.lendings[lending.ID()] = lending

	return nil
}

func (tx *transaction) Save(_ context.Context, lending domain.Lending) error {
	err := tx.store.fail("save")
	if err != nil {
		return err
	}

	current, found := tx.lendings[lending.ID()]
	if !found {
		return domain.ErrNotFound
	}

	if current.Version() != lending.Version() {
		return domain.ErrVersionConflict
	}

	stored, err := domain.Restore(
		lending.ID(),
		lending.Borrower(),
		lending.ExpiresAt(),
		lending.Limits(),
		lending.Status(),
		lending.Version()+1,
	)
	if err != nil {
		return err
	}

	tx.lendings[lending.ID()] = stored

	return nil
}

func (tx *transaction) Usage(_ context.Context, id domain.ID) (domain.Resources, error) {
	return tx.store.Usages[id], tx.store.fail("usage")
}

func (tx *transaction) FindReceipt(
	_ context.Context,
	actorID, key string,
) (processmanager.Receipt, bool, error) {
	receipt, found := tx.receipts[[2]string{actorID, key}]

	return receipt, found, tx.store.fail("find_receipt")
}

func (tx *transaction) FindOperation(
	_ context.Context,
	id string,
) (processmanager.OperationView, error) {
	err := tx.store.fail("find_operation")
	if err != nil {
		return processmanager.OperationView{}, err
	}

	for key := range tx.receipts {
		receipt := tx.receipts[key]
		if receipt.Operation.ID == id {
			return receipt.Operation, nil
		}
	}

	return processmanager.OperationView{}, app.ErrOperationNotFound
}

func (tx *transaction) HasUnfinishedOperation(_ context.Context, id domain.ID) (bool, error) {
	return tx.busy[id], tx.store.fail("pending")
}

func (tx *transaction) AddReceipt(_ context.Context, receipt *processmanager.Receipt) error {
	err := tx.store.fail("receipt")
	if err != nil {
		return err
	}

	key := [2]string{receipt.ActorID, receipt.Key}
	if _, exists := tx.receipts[key]; exists {
		return domain.ErrVersionConflict
	}

	for receiptKey := range tx.receipts {
		existing := tx.receipts[receiptKey]
		if existing.Operation.ID == receipt.Operation.ID {
			return domain.ErrVersionConflict
		}
	}

	tx.receipts[key] = *receipt
	tx.busy[domain.ID(receipt.Operation.TargetID)] = true

	return nil
}

// Membership は fake の所属の有効期間。除外や所属削除は項目を取り除いて表す。
type Membership struct {
	OrganizationID string
	ValidUntil     time.Time
}

// Access は認証後のプロフィールと借り手・所属照会の fake。
type Access struct {
	// Roles は利用者 ID ごとの保存済みの役割（"owner" が貸し手）。ない利用者は未認証として扱う。
	Roles       map[string]string
	Borrowers   map[string]appactor.BorrowerReference
	Memberships map[string][]Membership
	Failure     error
}

// IsLender はリクエストで渡した Role を信用せず保存済みプロフィールを使う。
func (a *Access) IsLender(_ context.Context, caller appactor.Principal) (bool, error) {
	role, found := a.Roles[caller.UserID]
	if !found || caller.UserID == "" {
		return false, apperror.Unauthenticated()
	}

	if a.Failure != nil {
		return false, a.Failure
	}

	return role == "owner", nil
}

// VerifyBorrower は登録された個人・承認済み組織だけを受け入れる。
func (a *Access) VerifyBorrower(_ context.Context, borrower appactor.BorrowerReference) error {
	registered, found := a.Borrowers[borrower.UserID+borrower.OrganizationID]
	if !found || registered != borrower {
		return apperror.NotFound("borrower.not_found")
	}

	return a.Failure
}

// ActingBorrower は本人か、有効期限前の所属がある組織だけを返す。
func (a *Access) ActingBorrower(
	_ context.Context,
	userID, borrowerID string,
	now time.Time,
) (appactor.BorrowerReference, error) {
	if userID != "" && borrowerID == userID {
		return appactor.BorrowerReference{UserID: userID, OrganizationID: ""}, a.Failure
	}

	for _, membership := range a.Memberships[userID] {
		if membership.OrganizationID == borrowerID && now.Before(membership.ValidUntil) {
			return appactor.BorrowerReference{UserID: "", OrganizationID: borrowerID}, a.Failure
		}
	}

	return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
}

// Clock はテストで指定した現在時刻を返す。
type Clock struct{ Time time.Time }

// Now は固定時刻を返す。
func (c *Clock) Now() time.Time { return c.Time }

// IDs は並行呼び出しで重複しないテスト ID を生成する。
type IDs struct{ next atomic.Uint64 }

// NewLendingID は貸出 ID を返す。
func (i *IDs) NewLendingID() domain.ID { return domain.ID(fmt.Sprintf("lending-%d", i.next.Add(1))) }

// NewOperationID は Operation ID を返す。
func (i *IDs) NewOperationID() app.OperationID {
	return app.OperationID(fmt.Sprintf("operation-%d", i.next.Add(1)))
}
