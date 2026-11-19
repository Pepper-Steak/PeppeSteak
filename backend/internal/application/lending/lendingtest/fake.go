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

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// Store はコピーで transaction を実行し、成功時だけ置き換える fake。
// 公開フィールドのテスト用設定は要求の開始前・終了後に行う。
type Store struct {
	mu           sync.Mutex
	Lendings     map[domain.ID]domain.Lending
	Receipts     map[[2]string]app.Receipt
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
		Receipts: map[[2]string]app.Receipt{}, Busy: map[domain.ID]bool{},
		Usages: map[domain.ID]domain.Resources{}, FailAt: "", Failure: nil,
		FailuresLeft: 0, OnFailure: nil,
	}
}

type transaction struct {
	store    *Store
	lendings map[domain.ID]domain.Lending
	receipts map[[2]string]app.Receipt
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
		if existing.Borrower() == lending.Borrower() && existing.Status() != domain.Terminated {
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

	if tx.lendings[lending.ID()].Version() != lending.Version() {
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
) (app.Receipt, bool, error) {
	receipt, found := tx.receipts[[2]string{actorID, key}]

	return receipt, found, tx.store.fail("find_receipt")
}

func (tx *transaction) FindOperation(
	_ context.Context,
	actorID, id string,
) (app.OperationView, error) {
	err := tx.store.fail("find_operation")
	if err != nil {
		return app.OperationView{}, err
	}

	for key, receipt := range tx.receipts {
		if key[0] == actorID && receipt.Operation.ID == id {
			return receipt.Operation, nil
		}
	}

	return app.OperationView{}, domain.ErrNotFound
}

func (tx *transaction) HasPendingOperation(_ context.Context, id domain.ID) (bool, error) {
	return tx.busy[id], tx.store.fail("pending")
}

func (tx *transaction) AddReceipt(_ context.Context, receipt app.Receipt) error {
	err := tx.store.fail("receipt")
	if err != nil {
		return err
	}

	key := [2]string{receipt.ActorID, receipt.Key}
	if _, exists := tx.receipts[key]; exists {
		return domain.ErrVersionConflict
	}

	for _, existing := range tx.receipts {
		if existing.Operation.ID == receipt.Operation.ID {
			return domain.ErrVersionConflict
		}
	}

	tx.receipts[key] = receipt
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
	Profiles    map[string]identity.MeView
	Borrowers   map[string]identity.BorrowerReference
	Memberships map[string][]Membership
	Failure     error
}

// GetMe はリクエストで渡した Role を信用せず保存済みプロフィールを使う。
func (a *Access) GetMe(_ context.Context, caller identity.Principal) (identity.MeView, error) {
	profile, found := a.Profiles[caller.UserID]
	if !found {
		return identity.MeView{}, apperror.Unauthenticated()
	}

	return profile, a.Failure
}

// ResolveBorrower は登録された個人・承認済み組織だけを返す。
func (a *Access) ResolveBorrower(_ context.Context, id string) (identity.BorrowerReference, error) {
	borrower, found := a.Borrowers[id]
	if !found {
		return identity.BorrowerReference{}, apperror.NotFound("borrower.not_found")
	}

	return borrower, a.Failure
}

// ActiveOrganizationIDs は有効期限前の所属を返す。
func (a *Access) ActiveOrganizationIDs(
	_ context.Context,
	userID string,
	now time.Time,
) ([]string, error) {
	var result []string

	for _, membership := range a.Memberships[userID] {
		if now.Before(membership.ValidUntil) {
			result = append(result, membership.OrganizationID)
		}
	}

	return result, a.Failure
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
