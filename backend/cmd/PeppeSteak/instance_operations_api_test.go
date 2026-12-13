package main

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	lendinghandler "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/lending"
)

func TestOperationPollingWithoutLending(t *testing.T) {
	t.Parallel()

	api := newVMAPI(t)
	path := "/api/v1/operations/missing"
	expectVMStatus(t, api.call(t, "alice", http.MethodGet, path, "", ""), http.StatusNotImplemented)
	api.store.data.readError = errVMWrite
	expectVMStatus(
		t,
		api.call(t, "alice", http.MethodGet, path, "", ""),
		http.StatusInternalServerError,
	)
	api.store.data.readError = apperror.New(
		apperror.KindForbidden,
		"auth.owner_required",
		"forbidden",
	)
	expectVMStatus(t, api.call(t, "alice", http.MethodGet, path, "", ""), http.StatusForbidden)
}

func TestOperationPollingWithoutStore(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name    string
		handler *lendinghandler.Handler
	}{
		{name: "missing handler"},
		{name: "unwired handler", handler: lendinghandler.NewHandler(nil)},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			server := httpapi.NewServer(
				httpapi.Handlers{Lending: testCase.handler, Instances: pres.Handler{}},
			)
			api := newVMAPIWithServer(t, newVMStore(), server)
			path := "/api/v1/operations/missing"
			expectVMStatus(
				t,
				api.call(t, "", http.MethodGet, path, "", ""),
				http.StatusUnauthorized,
			)
			expectVMStatus(
				t,
				api.call(t, "alice", http.MethodGet, path, "", ""),
				http.StatusNotImplemented,
			)
		})
	}
}

func TestDeleteRejectedForUnavailableLending(t *testing.T) {
	t.Parallel()

	for _, leaseStatus := range []string{"paused", "terminating", "terminated", "expired"} {
		t.Run(leaseStatus, func(t *testing.T) {
			t.Parallel()

			api := newVMAPI(t)
			expectVMStatus(
				t,
				api.call(t, "alice", http.MethodPost, createPath, "create-key", createBody),
				202,
			)
			instance := &api.store.data.vm
			instance.Lifecycle = domain.LifecycleReady
			instance.ActiveOperationID = ""

			if leaseStatus == "expired" {
				api.store.data.lease.ExpiresAt = time.Now()
			} else {
				api.store.data.lease.Status = leaseStatus
			}

			res := api.call(
				t,
				"alice",
				http.MethodDelete,
				"/api/v1/instances/"+instance.ID,
				"delete-key",
				"",
			)
			expectVMStatus(t, res, 409)

			if !strings.Contains(res.Body.String(), "lending.inactive") ||
				instance.Lifecycle != domain.LifecycleReady || api.store.data.count != 1 ||
				len(api.store.data.receipts) != 1 {
				t.Fatalf("unexpected rejection: %s", res.Body)
			}
		})
	}
}

func TestDeleteAfterInterruptedCreation(t *testing.T) {
	t.Parallel()

	for _, lifecycle := range []domain.Lifecycle{
		domain.LifecycleCreating, domain.LifecycleAwaitingFirstBoot,
	} {
		for _, status := range []string{"failed", "waiting_for_input", "pending", "running"} {
			t.Run(string(lifecycle)+"/"+status, func(t *testing.T) {
				t.Parallel()
				testDeleteAfterCreation(t, lifecycle, status)
			})
		}
	}
}
