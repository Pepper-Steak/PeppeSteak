package main

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/processmanager"
)

var errRetryReceiptWrite = errors.New("receipt insert failed")

type retryJob struct {
	record          app.RetryRecord
	taskID          string
	confirmedResult string
	attempts        int
	blocked         bool
}

type retryKey struct {
	actor string
	key   string
}

type retryMemory struct {
	jobs     map[string]retryJob
	receipts map[retryKey]app.RetryReceipt
}

type retryStore struct {
	retryMemory

	mu            sync.Mutex
	lease         domain.LendingProgress
	writeError    error
	conflictState domain.Status
}

func newRetryStore(record *app.OperationView, now time.Time) *retryStore {
	memory := retryMemory{
		jobs: map[string]retryJob{
			record.ID: {
				record: app.RetryRecord{View: *record, Version: 1},
				taskID: "external-task", confirmedResult: "vmid=100", attempts: 3,
			},
		},
		receipts: make(map[retryKey]app.RetryReceipt),
	}

	return &retryStore{
		retryMemory: memory,
		lease:       domain.LendingProgress{State: "active", ExpiresAt: now.Add(time.Hour)},
	}
}

func (store *retryStore) FindOperation(
	ctx context.Context,
	_ appactor.Principal,
	id string,
) (app.OperationView, bool, error) {
	return store.FindOperationRecord(ctx, id)
}

func (store *retryStore) FindOperationRecord(
	_ context.Context,
	id string,
) (app.OperationView, bool, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	job, found := store.jobs[id]

	return job.record.View, found, nil
}

func (store *retryStore) ListOperations(
	_ context.Context,
	borrower app.BorrowerData,
) ([]app.OperationView, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	var views []app.OperationView

	for id := range store.jobs {
		record := store.jobs[id].record
		if record.View.Borrower == borrower {
			views = append(views, record.View)
		}
	}

	return views, nil
}

func (store *retryStore) TransactRetry(_ context.Context, apply func(app.RetryTx) error) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	memory := retryMemory{
		jobs:     maps.Clone(store.jobs),
		receipts: maps.Clone(store.receipts),
	}
	tx := &retryTransaction{retryMemory: memory, store: store}

	err := apply(tx)
	if err == nil {
		store.retryMemory = tx.retryMemory
	}

	return err
}

type retryTransaction struct {
	retryMemory

	store *retryStore
}

func (tx *retryTransaction) ReadForRetry(
	_ context.Context,
	id string,
) (app.RetryRecord, bool, error) {
	job, found := tx.jobs[id]

	return job.record, found, nil
}

func (tx *retryTransaction) LendingProgress(
	_ context.Context,
	lendingID string,
) (domain.LendingProgress, error) {
	if lendingID != "lease" {
		return domain.LendingProgress{}, errOperationRead
	}

	return tx.store.lease, nil
}

func (tx *retryTransaction) FindRetryReceipt(
	_ context.Context,
	actor, key string,
) (app.RetryReceipt, bool, error) {
	receipt, found := tx.receipts[retryKey{actor: actor, key: key}]

	return receipt, found, nil
}

func (tx *retryTransaction) UpdateRetry(_ context.Context, change app.RetryChange) error {
	job := tx.jobs[change.OperationID]
	if tx.store.conflictState != "" {
		// Model a Worker update or VM deletion winning after the retry read.
		job.record.View.Status = string(tx.store.conflictState)
		job.record.Version++
		tx.store.jobs[change.OperationID] = job
		tx.store.conflictState = ""
	}

	if job.record.Version != change.ExpectedVersion {
		return app.ErrRetryConflict
	}

	view := &job.record.View
	view.Steps = slices.Clone(view.Steps)
	view.Steps[change.Transition.StepIndex].Status = string(domain.Pending)
	view.Status = string(change.Transition.Status)
	view.Failure = nil
	view.UpdatedAt = change.Transition.UpdatedAt
	job.record.Version++
	job.blocked = change.CancelBeforeRun
	tx.jobs[change.OperationID] = job

	return nil
}

func (tx *retryTransaction) AddRetryReceipt(
	_ context.Context,
	actor, key string,
	receipt *app.RetryReceipt,
) error {
	if tx.store.writeError != nil {
		return tx.store.writeError
	}

	entry := retryKey{actor: actor, key: key}
	if _, found := tx.receipts[entry]; found {
		return app.ErrRetryConflict
	}

	tx.receipts[entry] = *receipt

	return nil
}

func (store *retryStore) job(t *testing.T, id string) retryJob {
	t.Helper()
	store.mu.Lock()
	defer store.mu.Unlock()

	job, found := store.jobs[id]
	if !found {
		t.Fatalf("missing retry job %s", id)
	}

	return job
}

func (store *retryStore) recordWorkerState(id string, status domain.Status) {
	store.mu.Lock()
	defer store.mu.Unlock()

	job := store.jobs[id]
	job.record.View.Status = string(status)
	job.record.Version++
	store.jobs[id] = job
}

func (store *retryStore) assertUnchangedRetry(
	t *testing.T,
	original *app.OperationView,
	status domain.Status,
) {
	t.Helper()
	store.mu.Lock()
	defer store.mu.Unlock()

	want := *original
	want.Status = string(status)
	job := store.jobs[original.ID]

	if !reflect.DeepEqual(job.record.View, want) || len(store.receipts) != 0 || job.blocked {
		t.Fatalf("retry wrote changes on failure: job=%+v receipts=%v", job, store.receipts)
	}
}
