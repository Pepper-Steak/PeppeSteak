package lendingtest

import (
	"context"
	"errors"
	"testing"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

var errContractRollback = errors.New("contract: roll back")

// 契約のテストで保存する貸出の上限。
const (
	contractCPUCores    = 4
	contractMemoryMiB   = 8192
	contractStorageGiB  = 100
	contractInstances   = 2
	contractPublicNames = 1
	savedVersion        = 2
)

type storeContract struct {
	name string
	run  func(t *testing.T, store app.Store)
}

// RunStoreContract は貸出の保存先の port が約束する振る舞いを確かめる。
// fake と SQLite の実装の両方にかけ、application のテストが実装と違う前提で通らないようにする。
func RunStoreContract(t *testing.T, newStore func(t *testing.T) app.Store) {
	t.Helper()

	for _, contract := range []storeContract{
		{name: "add and find", run: contractAddAndFind},
		{name: "find missing", run: contractFindMissing},
		{name: "one open lending per borrower", run: contractOneOpenLending},
		{name: "save checks version", run: contractSaveVersion},
		{name: "roll back on error", run: contractRollback},
		{name: "receipts and operations", run: contractReceipts},
		{name: "receipt uniqueness", run: contractReceiptUniqueness},
	} {
		t.Run(contract.name, func(t *testing.T) {
			t.Parallel()

			contract.run(t, newStore(t))
		})
	}
}

func contractAddAndFind(t *testing.T, store app.Store) {
	t.Helper()

	added := contractLending(t, "lending-1", contractAlice(t), domain.Active, 1)

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		return tx.Add(ctx, added)
	})

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		found, err := tx.Find(ctx, added.ID())
		if err != nil {
			return err
		}

		requireSameLending(t, found, added)

		listed, err := tx.List(ctx)
		if err != nil {
			return err
		}

		if len(listed) != 1 || listed[0].ID() != added.ID() {
			t.Errorf("List() = %v, want only %s", listed, added.ID())
		}

		return nil
	})
}

func contractFindMissing(t *testing.T, store app.Store) {
	t.Helper()

	err := store.Transact(t.Context(), func(tx app.Transaction) error {
		_, findErr := tx.Find(t.Context(), "missing")

		return findErr
	})
	requireIs(t, err, domain.ErrNotFound)
}

func contractOneOpenLending(t *testing.T, store app.Store) {
	t.Helper()

	alice := contractAlice(t)
	first := contractLending(t, "lending-1", alice, domain.Active, 1)

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		return tx.Add(ctx, first)
	})

	err := store.Transact(t.Context(), func(tx app.Transaction) error {
		return tx.Add(t.Context(), contractLending(t, "lending-2", alice, domain.Paused, 1))
	})
	requireIs(t, err, domain.ErrDuplicate)

	organization, err := domain.NewBorrower("", "alice")
	if err != nil {
		t.Fatal(err)
	}

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		return tx.Add(ctx, contractLending(t, "lending-3", organization, domain.Active, 1))
	})

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		return tx.Save(ctx, contractLending(t, "lending-1", alice, domain.Terminated, 1))
	})

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		return tx.Add(ctx, contractLending(t, "lending-4", alice, domain.Active, 1))
	})
}

func contractSaveVersion(t *testing.T, store app.Store) {
	t.Helper()

	alice := contractAlice(t)

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		return tx.Add(ctx, contractLending(t, "lending-1", alice, domain.Active, 1))
	})

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		return tx.Save(ctx, contractLending(t, "lending-1", alice, domain.Paused, 1))
	})

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		found, err := tx.Find(ctx, "lending-1")
		if err != nil {
			return err
		}

		requireSameLending(
			t,
			found,
			contractLending(t, "lending-1", alice, domain.Paused, savedVersion),
		)

		return nil
	})

	err := store.Transact(t.Context(), func(tx app.Transaction) error {
		return tx.Save(t.Context(), contractLending(t, "lending-1", alice, domain.Active, 1))
	})
	requireIs(t, err, domain.ErrVersionConflict)

	err = store.Transact(t.Context(), func(tx app.Transaction) error {
		return tx.Save(t.Context(), contractLending(t, "missing", alice, domain.Active, 1))
	})
	requireIs(t, err, domain.ErrNotFound)
}

func contractRollback(t *testing.T, store app.Store) {
	t.Helper()

	err := store.Transact(t.Context(), func(tx app.Transaction) error {
		addErr := tx.Add(
			t.Context(),
			contractLending(t, "lending-1", contractAlice(t), domain.Active, 1),
		)
		if addErr != nil {
			return addErr
		}

		return errContractRollback
	})
	requireIs(t, err, errContractRollback)

	err = store.Transact(t.Context(), func(tx app.Transaction) error {
		_, findErr := tx.Find(t.Context(), "lending-1")

		return findErr
	})
	requireIs(t, err, domain.ErrNotFound)
}

func contractReceipts(t *testing.T, store app.Store) {
	t.Helper()

	receipt := contractReceipt("key-1", "operation-1")

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		return tx.AddReceipt(ctx, &receipt)
	})

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		found, exists, err := tx.FindReceipt(ctx, "owner", "key-1")
		if err != nil {
			return err
		}

		if !exists || found.Request != receipt.Request {
			t.Errorf("FindReceipt() = %+v, %t, want %+v", found, exists, receipt)
		}

		requireSameOperation(t, &found.Operation, &receipt.Operation)

		for _, other := range [][2]string{{"owner", "key-2"}, {"alice", "key-1"}} {
			_, exists, err = tx.FindReceipt(ctx, other[0], other[1])
			if err != nil {
				return err
			}

			if exists {
				t.Errorf(
					"FindReceipt(%s, %s) found a receipt of another request",
					other[0],
					other[1],
				)
			}
		}

		operation, err := tx.FindOperation(ctx, "operation-1")
		if err != nil {
			return err
		}

		requireSameOperation(t, &operation, &receipt.Operation)

		return requireUnfinished(ctx, t, tx)
	})

	err := store.Transact(t.Context(), func(tx app.Transaction) error {
		_, findErr := tx.FindOperation(t.Context(), "missing")

		return findErr
	})
	requireIs(t, err, app.ErrOperationNotFound)
}

func requireUnfinished(ctx context.Context, t *testing.T, tx app.Transaction) error {
	t.Helper()

	for id, want := range map[domain.ID]bool{"lending-1": true, "lending-2": false} {
		unfinished, err := tx.HasUnfinishedOperation(ctx, id)
		if err != nil {
			return err
		}

		if unfinished != want {
			t.Errorf("HasUnfinishedOperation(%s) = %t, want %t", id, unfinished, want)
		}
	}

	return nil
}

func contractReceiptUniqueness(t *testing.T, store app.Store) {
	t.Helper()

	first := contractReceipt("key-1", "operation-1")

	transact(t, store, func(ctx context.Context, tx app.Transaction) error {
		return tx.AddReceipt(ctx, &first)
	})

	duplicates := []processmanager.Receipt{
		contractReceipt("key-1", "operation-2"),
		contractReceipt("key-2", "operation-1"),
	}

	for index := range duplicates {
		err := store.Transact(t.Context(), func(tx app.Transaction) error {
			return tx.AddReceipt(t.Context(), &duplicates[index])
		})
		requireIs(t, err, domain.ErrVersionConflict)
	}
}

func transact(
	t *testing.T,
	store app.Store,
	fn func(ctx context.Context, tx app.Transaction) error,
) {
	t.Helper()

	err := store.Transact(t.Context(), func(tx app.Transaction) error {
		return fn(t.Context(), tx)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func requireIs(t *testing.T, err, target error) {
	t.Helper()

	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want %v", err, target)
	}
}

func contractAlice(t *testing.T) domain.Borrower {
	t.Helper()

	borrower, err := domain.NewBorrower("alice", "")
	if err != nil {
		t.Fatal(err)
	}

	return borrower
}

// contractTime は秒未満を持つ時刻にし、保存で精度が落ちないことを確かめる。
func contractTime() time.Time { return time.Date(2030, 1, 2, 3, 4, 5, 600, time.UTC) }

func contractLending(
	t *testing.T,
	id domain.ID,
	borrower domain.Borrower,
	status domain.Status,
	version int,
) domain.Lending {
	t.Helper()

	limits, err := domain.NewResources(
		contractCPUCores,
		contractMemoryMiB,
		contractStorageGiB,
		contractInstances,
		contractPublicNames,
	)
	if err != nil {
		t.Fatal(err)
	}

	lending, err := domain.Restore(id, borrower, contractTime(), limits, status, version)
	if err != nil {
		t.Fatal(err)
	}

	return lending
}

// contractReceipt は貸し手 owner が lending-1 の一時停止を依頼した受付記録を作る。
func contractReceipt(key, operationID string) processmanager.Receipt {
	const (
		actor     = "owner"
		lendingID = "lending-1"
	)

	return processmanager.Receipt{
		ActorID: actor,
		Key:     key,
		Request: processmanager.NewRequestIdentity(
			processmanager.TargetLending,
			string(app.Pause),
			lendingID,
		),
		Operation: processmanager.OperationView{
			ID:          operationID,
			Kind:        string(app.Pause),
			TargetType:  processmanager.TargetLending,
			TargetID:    lendingID,
			Borrower:    processmanager.BorrowerData{Kind: "", ID: ""},
			LendingID:   "",
			RequestedBy: actor,
			Status:      processmanager.StatusPending,
			Steps:       nil,
			Failure:     nil,
			CreatedAt:   contractTime(),
			UpdatedAt:   contractTime(),
		},
	}
}

func requireSameLending(t *testing.T, got, want domain.Lending) {
	t.Helper()

	if got.ID() != want.ID() || got.Borrower() != want.Borrower() ||
		!got.ExpiresAt().Equal(want.ExpiresAt()) || got.Limits() != want.Limits() ||
		got.Status() != want.Status() || got.Version() != want.Version() {
		t.Errorf("lending = %+v, want %+v", got, want)
	}
}

// requireSameOperation は保存先が受付時に記録する項目だけを比べる。
// 借り手と段階は application が貸出から埋める。
func requireSameOperation(t *testing.T, got, want *processmanager.OperationView) {
	t.Helper()

	if got.ID != want.ID || got.Kind != want.Kind || got.TargetType != want.TargetType ||
		got.TargetID != want.TargetID || got.RequestedBy != want.RequestedBy ||
		got.Status != want.Status || !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("operation = %+v, want %+v", *got, *want)
	}
}
