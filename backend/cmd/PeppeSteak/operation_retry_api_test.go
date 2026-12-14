package main

import (
	"bytes"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	applending "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const retryKeyFirst = "retry-key-01"

func (c *apiClient) retry(user, id, key string) response {
	c.t.Helper()

	headers := map[string]string{"Origin": testOrigin, "Sec-Fetch-Site": "same-origin"}
	if user != "" {
		headers["Cookie"] = httpapi.SessionCookieName + "=" + user
	}

	if key != "" {
		headers["Idempotency-Key"] = key
	}

	return c.raw(http.MethodPost, "/api/v1/operations/"+id+"/retry", nil, headers)
}

func TestRetryResumesExistingOperation(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()

	for _, testCase := range []struct {
		name  string
		index int
	}{{"failed operation", 3}, {"waiting operation", 4}} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			history := retryHistory(now)
			original := &history[testCase.index]
			store := newRetryStore(original, now)
			api := newOperationHTTP(
				t,
				store,
				store,
				operationAccess{},
				func() time.Time { return now },
			)

			accepted := api.retry("alice", original.ID, retryKeyFirst)
			if accepted.status != http.StatusAccepted ||
				accepted.header.Get("Location") != "/api/v1/operations/"+original.ID {
				t.Fatalf("retry %s: %d %s", original.Status, accepted.status, accepted.body)
			}

			var view openapi.Operation

			accepted.json(t, &view)
			assertRetryProgress(t, &view, original, now)

			job := store.job(t, original.ID)
			if job.record.Version != 2 || job.taskID != "external-task" ||
				job.confirmedResult != "vmid=100" || job.attempts != 3 {
				t.Fatalf("lost execution metadata: %+v", job)
			}

			detail := api.as("alice", http.MethodGet, "/operations/"+original.ID, nil)
			if detail.status != http.StatusOK || !bytes.Equal(detail.body, accepted.body) {
				t.Fatalf("detail: %d %s", detail.status, detail.body)
			}

			list := api.as("alice", http.MethodGet, "/borrowers/alice/operations", nil)

			var items openapi.OperationList

			list.json(t, &items)

			if list.status != http.StatusOK || len(items.Items) != 1 ||
				!reflect.DeepEqual(items.Items[0], view) {
				t.Fatalf("history: %d %s", list.status, list.body)
			}
		})
	}
}

func retryHistory(now time.Time) []app.OperationView {
	history := operationHistory(app.BorrowerData{Kind: appactor.BorrowerKindUser, ID: "alice"}, now)
	for index := range history {
		history[index].UpdatedAt = now.Add(-time.Second)
	}

	return history
}

func assertRetryProgress(
	t *testing.T,
	view *openapi.Operation,
	original *app.OperationView,
	now time.Time,
) {
	t.Helper()

	if view.Id != original.ID || view.Status != openapi.OperationStatusPending ||
		view.Failure != nil || !view.UpdatedAt.Equal(now) || !view.CreatedAt.Equal(original.CreatedAt) ||
		view.RequestedBy == nil || *view.RequestedBy != original.RequestedBy ||
		len(view.Steps) != len(original.Steps) {
		t.Fatalf("retry progress: %+v", view)
	}

	for index, step := range original.Steps {
		want := step.Status
		if step.Name == original.Failure.Step {
			want = string(domain.Pending)
		}

		got := view.Steps[index]
		if string(got.Name) != step.Name || string(got.Status) != want {
			t.Errorf("step %d: %+v, want %s %s", index, got, step.Name, want)
		}
	}
}

func TestRetryAuthorization(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()

	for _, test := range []struct {
		name       string
		user       string
		borrower   string
		borrowKind string
		target     string
		member     bool
		status     int
		code       string
	}{
		{"member", "alice", "team", "organization", "instance", true, http.StatusAccepted, ""},
		{"expired", "alice", "team", "organization", "instance", false, http.StatusNotFound, "operation.not_found"},
		{"unrelated", "bob", "alice", "user", "instance", false, http.StatusNotFound, "operation.not_found"},
		{"collision", "alice", "alice", "organization", "instance", false, http.StatusNotFound, "operation.not_found"},
		{"anonymous", "", "alice", "user", "instance", false, http.StatusUnauthorized, "auth.unauthenticated"},
		{"owner", "owner", "team", "organization", "instance", false, http.StatusAccepted, ""},
		{"lending owner", "owner", "alice", "user", "lending", false, http.StatusAccepted, ""},
		{"lending borrower", "alice", "alice", "user", "lending", false, http.StatusForbidden, "auth.owner_required"},
		{"hidden lending", "bob", "alice", "user", "lending", false, http.StatusNotFound, "operation.not_found"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			record := retryHistory(now)[3]
			record.Borrower = app.BorrowerData{ID: test.borrower, Kind: test.borrowKind}
			record.TargetType = test.target

			if test.target == "lending" {
				record.Kind, record.TargetID = "pause_lending", "lease"
				record.Steps = []app.OperationStepView{{Name: "remove_routes", Status: "failed"}}
				record.Failure.Step = "remove_routes"
			}

			var access operationAccess
			if test.member {
				access.membershipUntil = now.Add(time.Minute)
			}

			store := newRetryStore(&record, now)
			api := newOperationHTTP(t, store, store, access, func() time.Time { return now })
			res := api.retry(test.user, record.ID, retryKeyFirst)

			if test.code != "" {
				requireProblem(t, res, test.status, test.code)
			} else if res.status != test.status {
				t.Fatalf("retry: %d %s", res.status, res.body)
			}
		})
	}
}

func TestRetryRejectsOtherStatesAndInvalidRequests(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	history := retryHistory(now)

	for _, testCase := range []struct {
		name  string
		index int
	}{
		{"running operation", 0},
		{"pending operation", 1},
		{"succeeded operation", 2},
		{"instance creation", 5},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			record := retryHistory(now)[testCase.index]
			if testCase.index == 5 {
				record.Kind, record.TargetType, record.TargetID = "create_instance", "instance", "vm"
			}

			store := newRetryStore(&record, now)
			api := newOperationHTTP(
				t,
				store,
				store,
				operationAccess{},
				func() time.Time { return now },
			)
			requireProblem(
				t,
				api.retry("alice", record.ID, retryKeyFirst),
				http.StatusConflict,
				"operation.not_retryable",
			)

			if job := store.job(t, record.ID); job.record.Version != 1 {
				t.Fatalf("rejected operation updated: %+v", job)
			}
		})
	}

	t.Run("missing operation", func(t *testing.T) {
		t.Parallel()

		store := newRetryStore(&history[3], now)
		api := newOperationHTTP(t, store, store, operationAccess{}, func() time.Time { return now })
		requireProblem(
			t,
			api.retry("alice", "missing", retryKeyFirst),
			http.StatusNotFound,
			"operation.not_found",
		)
	})

	for _, testCase := range []struct {
		name string
		key  string
	}{
		{"too short", "short"},
		{"too long", strings.Repeat("x", 129)},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			history := retryHistory(now)
			store := newRetryStore(&history[3], now)
			api := newOperationHTTP(
				t,
				store,
				store,
				operationAccess{},
				func() time.Time { return now },
			)
			requireProblem(
				t,
				api.retry("alice", "stopped", testCase.key),
				http.StatusUnprocessableEntity,
				"request.invalid_idempotency_key",
			)
		})
	}

	t.Run("missing key", func(t *testing.T) {
		t.Parallel()

		history := retryHistory(now)
		store := newRetryStore(&history[3], now)
		api := newOperationHTTP(t, store, store, operationAccess{}, func() time.Time { return now })
		requireProblem(
			t,
			api.retry("alice", "stopped", ""),
			http.StatusBadRequest,
			"request.malformed",
		)
	})
}

func TestRetryReceiptReauthorizesAndPreservesSnapshot(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	record := retryHistory(now)[3]
	record.Borrower = app.BorrowerData{Kind: appactor.BorrowerKindOrganization, ID: "team"}
	store := newRetryStore(&record, now)
	store.receipts[retryKey{actor: "alice", key: "existing-01"}] = app.Receipt{
		ActorID: "alice",
		Key:     "existing-01",
		Request: app.NewRequestIdentity("stop_instance", record.ID),
	}
	access := operationAccess{membershipUntil: now.Add(time.Minute)}

	var clock atomic.Int64

	clock.Store(now.Unix())

	api := newOperationHTTP(t, store, store, access, func() time.Time {
		return time.Unix(clock.Load(), 0).UTC()
	})
	mismatch := api.retry("alice", record.ID, "existing-01")
	requireProblem(t, mismatch, http.StatusUnprocessableEntity, "request.idempotency_mismatch")

	first := api.retry("alice", record.ID, retryKeyFirst)
	if first.status != http.StatusAccepted {
		t.Fatalf("first retry: %d %s", first.status, first.body)
	}

	store.recordWorkerState(record.ID, domain.Running)
	store.mu.Lock()
	store.jobs["other"] = retryJob{record: app.RetryRecord{
		View: app.OperationView{ID: "other", Borrower: record.Borrower, TargetType: "instance"},
	}}
	store.mu.Unlock()

	replay := api.retry("alice", record.ID, retryKeyFirst)
	assertRetryReplay(t, replay, first)

	job := store.job(t, record.ID)
	if job.record.Version != 3 || job.record.View.Status != "running" {
		t.Fatalf("replay changed current operation: %+v", job)
	}

	requireProblem(
		t,
		api.retry("alice", "other", retryKeyFirst),
		http.StatusUnprocessableEntity,
		"request.idempotency_mismatch",
	)
	clock.Store(access.membershipUntil.Unix())
	requireProblem(
		t,
		api.retry("alice", record.ID, retryKeyFirst),
		http.StatusNotFound,
		"operation.not_found",
	)
}

func TestRetryLendingGuard(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()

	for _, test := range []struct {
		name    string
		index   int
		state   string
		blocked bool
	}{
		{"failed operation blocked while paused", 4, "paused", true},
		{"failed operation blocked while terminating", 4, "terminating", true},
		{"failed operation blocked while terminated", 4, "terminated", true},
		{"waiting operation allowed while paused", 3, "paused", false},
		{"waiting operation allowed while terminating", 3, "terminating", false},
		{"waiting operation allowed while terminated", 3, "terminated", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			record := retryHistory(now)[test.index]
			store := newRetryStore(&record, now)
			store.lease.State = domain.LendingState(test.state)
			api := newOperationHTTP(
				t,
				store,
				store,
				operationAccess{},
				func() time.Time { return now },
			)

			got := api.retry("alice", record.ID, retryKeyFirst)

			job := store.job(t, record.ID)
			if got.status != http.StatusAccepted || job.blocked != test.blocked ||
				job.record.View.Status != "pending" {
				t.Fatalf(
					"retry during %s: %d %s, blocked=%t",
					test.state,
					got.status,
					got.body,
					job.blocked,
				)
			}
		})
	}
}

type stoppedRetryExpectation struct {
	name    string
	state   string
	blocked bool
}

func TestRetryStoppedResumeAfterPausingAgain(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()

	for _, test := range []stoppedRetryExpectation{
		{"active lending", "active", false},
		{"paused lending", "paused", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assertStoppedLendingRetry(t, now, "resume", test)
		})
	}
}

func TestRetryStoppedPauseAfterResuming(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()

	for _, test := range []stoppedRetryExpectation{
		{"active lending", "active", true},
		{"paused lending", "paused", false},
		{"terminating lending", "terminating", false},
		{"terminated lending", "terminated", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assertStoppedLendingRetry(t, now, "pause", test)
		})
	}
}

func assertStoppedLendingRetry(
	t *testing.T,
	now time.Time,
	action string,
	expectation stoppedRetryExpectation,
) {
	t.Helper()

	var record app.OperationView
	if action == "resume" {
		record = stoppedLendingOperation(
			t,
			now,
			action,
			"resume_lending",
			[]app.OperationStepView{
				{Name: "restore_power", Status: "succeeded"},
				{Name: "restore_routes", Status: "failed"},
				{Name: "allow_bastion", Status: "pending"},
			},
			"restore_routes",
		)
	} else {
		record = stoppedLendingOperation(
			t,
			now,
			action,
			"pause_lending",
			[]app.OperationStepView{
				{Name: "remove_routes", Status: "succeeded"},
				{Name: "block_bastion", Status: "failed"},
				{Name: "power_off_instances", Status: "pending"},
			},
			"block_bastion",
		)
	}

	store := newRetryStore(&record, now)
	store.lease.State = domain.LendingState(expectation.state)
	api := newOperationHTTP(t, store, store, operationAccess{}, func() time.Time { return now })

	got := api.retry("owner", record.ID, retryKeyFirst)

	job := store.job(t, record.ID)
	if got.status != http.StatusAccepted || job.blocked != expectation.blocked {
		t.Fatalf(
			"%s retry during %s: %d %s, blocked=%t",
			action,
			expectation.state,
			got.status,
			got.body,
			job.blocked,
		)
	}
}

func stoppedLendingOperation(
	t *testing.T,
	now time.Time,
	id string,
	kind string,
	steps []app.OperationStepView,
	failedStep string,
) app.OperationView {
	t.Helper()

	record := retryHistory(now)[3]
	record.ID = id
	record.Kind = kind
	record.TargetType = "lending"
	record.TargetID = record.LendingID
	record.Steps = steps
	record.Failure.Step = failedStep

	return record
}

func TestRetryAtomicUpdate(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()

	for _, test := range []struct {
		name   string
		update domain.Status
		want   domain.Status
		status int
		code   string
	}{
		{"rollback on receipt error", "", domain.WaitingForInput, http.StatusInternalServerError, "internal"},
		{"worker won", domain.Running, domain.Running, http.StatusConflict, "operation.not_retryable"},
		{"vm deletion won", domain.Canceled, domain.Canceled, http.StatusConflict, "operation.not_retryable"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			record := retryHistory(now)[4]
			record.Kind, record.TargetType, record.TargetID = "create_instance", "instance", "vm"
			record.Steps = []app.OperationStepView{{Name: "await_host_key", Status: "failed"}}
			record.Failure.Step = "await_host_key"
			store := newRetryStore(&record, now)
			store.conflictState = test.update

			if test.update == "" {
				store.writeError = errRetryReceiptWrite
			}

			api := newOperationHTTP(
				t,
				store,
				store,
				operationAccess{},
				func() time.Time { return now },
			)
			requireProblem(t, api.retry("alice", record.ID, retryKeyFirst), test.status, test.code)
			store.assertUnchangedRetry(t, &record, test.want)
		})
	}
}

func TestConcurrentRetry(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0).UTC()
	for _, key := range []string{retryKeyFirst, "retry-key-02"} {
		record := retryHistory(now)[3]
		store := newRetryStore(&record, now)
		api := newOperationHTTP(t, store, store, operationAccess{}, func() time.Time { return now })

		var (
			pair [2]response
			wg   sync.WaitGroup
		)

		for index, requestKey := range []string{retryKeyFirst, key} {
			wg.Go(func() { pair[index] = api.retry("alice", record.ID, requestKey) })
		}

		wg.Wait()

		if key == retryKeyFirst {
			assertRetryReplay(t, pair[0], pair[1])
		} else {
			assertConcurrentRetry(t, pair)
		}

		if job := store.job(t, record.ID); job.record.Version != 2 {
			t.Fatalf("concurrent requests saved more than once: %+v", job)
		}
	}
}

func assertRetryReplay(t *testing.T, replay, accepted response) {
	t.Helper()

	if replay.status != http.StatusAccepted || accepted.status != http.StatusAccepted ||
		replay.header.Get("Location") != accepted.header.Get("Location") ||
		!bytes.Equal(replay.body, accepted.body) {
		t.Fatalf(
			"replay: %d %s; original: %d %s",
			replay.status,
			replay.body,
			accepted.status,
			accepted.body,
		)
	}
}

func assertConcurrentRetry(t *testing.T, pair [2]response) {
	t.Helper()

	if pair[0].status == http.StatusAccepted {
		pair[0], pair[1] = pair[1], pair[0]
	}

	requireProblem(t, pair[0], http.StatusConflict, "operation.not_retryable")

	if pair[1].status != http.StatusAccepted {
		t.Fatalf("different key: %d %s", pair[1].status, pair[1].body)
	}
}

// 再試行の判定は、貸出の一時停止を貸出コンテキストと同じ種類の文字列で見分ける。
func TestRetryRecognizesLendingPauseKind(t *testing.T) {
	t.Parallel()

	if domain.KindPauseLending != string(applending.Pause) {
		t.Fatalf(
			"KindPauseLending = %q, lending.Pause = %q",
			domain.KindPauseLending,
			applending.Pause,
		)
	}
}
