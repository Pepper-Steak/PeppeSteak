package main

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute/computetest"
	appoperations "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	presoperations "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
)

func TestOperationPollingWithoutLending(t *testing.T) {
	t.Parallel()

	api := newVMAPI(t)
	path := "/api/v1/operations/missing"
	expectVMStatus(t, api.call(t, "alice", http.MethodGet, path, "", ""), http.StatusNotImplemented)
	api.store.Data.ReadError = computetest.ErrWrite
	expectVMStatus(
		t,
		api.call(t, "alice", http.MethodGet, path, "", ""),
		http.StatusInternalServerError,
	)
	api.store.Data.ReadError = apperror.New(
		apperror.KindForbidden,
		"auth.owner_required",
		"forbidden",
	)
	expectVMStatus(t, api.call(t, "alice", http.MethodGet, path, "", ""), http.StatusForbidden)
}

func TestOperationPollingWithoutStore(t *testing.T) {
	t.Parallel()

	operations := appoperations.NewLegacyQueries(
		operationAccess{},
		appclock.Func(time.Now),
		appoperations.UnavailableDetails{},
	)
	server := httpapi.NewServer(httpapi.Handlers{
		Instances:        pres.Handler{},
		OperationQueries: presoperations.NewHandler(operations, nil),
	})
	api := newVMAPIWithServer(t, computetest.NewStore(time.Now()), server)
	path := "/api/v1/operations/missing"
	expectVMStatus(t, api.call(t, "", http.MethodGet, path, "", ""), http.StatusUnauthorized)
	expectVMStatus(
		t,
		api.call(t, "alice", http.MethodGet, path, "", ""),
		http.StatusNotImplemented,
	)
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
			instance := &api.store.Data.VM
			instance.Lifecycle = domain.LifecycleReady
			instance.ActiveOperationID = ""

			if leaseStatus == "expired" {
				api.store.Data.ActiveLease.ExpiresAt = time.Now()
			} else {
				api.store.Data.ActiveLease.Status = leaseStatus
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
				instance.Lifecycle != domain.LifecycleReady || api.store.Data.Reserved != 1 ||
				len(api.store.Data.Receipts) != 1 {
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
