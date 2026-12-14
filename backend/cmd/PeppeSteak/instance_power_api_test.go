package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

func TestInstancePowerAlreadyAtTarget(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		action     string
		power      domain.PowerState
		kind, step string
	}{
		{"start", domain.PowerRunning, app.Start, "power_on"},
		{"stop", domain.PowerStopped, app.Stop, "power_off"},
	} {
		t.Run(testCase.action, func(t *testing.T) {
			t.Parallel()

			api := newVMAPI(t)
			created := api.call(t, "alice", http.MethodPost, createPath, "create-key", createBody)
			expectVMStatus(t, created, http.StatusAccepted)

			instance := api.store.Data.VM
			instance.Lifecycle = domain.LifecycleReady
			instance.Desired = testCase.power
			instance.Observed = testCase.power
			instance.ObservedAt = time.Unix(100, 0).UTC()
			instance.ActiveOperationID = ""
			api.store.Data.VM = instance
			path := "/api/v1/instances/" + instance.ID + "/" + testCase.action

			first := api.call(t, "alice", http.MethodPost, path, "power-key", "")
			expectVMStatus(t, first, http.StatusAccepted)

			var operation openapi.Operation

			err := json.Unmarshal(first.Body.Bytes(), &operation)
			if err != nil || operation.Id == "" || string(operation.Kind) != testCase.kind ||
				operation.Target.Id != instance.ID || operation.Status != "pending" ||
				len(operation.Steps) != 1 || string(operation.Steps[0].Name) != testCase.step ||
				operation.Steps[0].Status != "pending" {
				t.Fatalf("unexpected power Operation: %s", first.Body)
			}

			location := first.Header().Get("Location")
			if location != "/api/v1/operations/"+operation.Id {
				t.Fatalf("unexpected Operation Location: %q", location)
			}

			poll := api.call(t, "alice", http.MethodGet, location, "", "")
			expectVMStatus(t, poll, http.StatusOK)

			if poll.Body.String() != first.Body.String() {
				t.Fatalf("stored Operation differs from acceptance: %s", poll.Body)
			}

			replay := api.call(t, "alice", http.MethodPost, path, "power-key", "")
			expectVMStatus(t, replay, http.StatusAccepted)

			if replay.Body.String() != first.Body.String() ||
				replay.Header().Get("Location") != location {
				t.Fatal("replay must return the original acceptance")
			}

			expectVMStatus(
				t,
				api.call(t, "alice", http.MethodPost, path, "another-key", ""),
				http.StatusConflict,
			)

			instance.ActiveOperationID = operation.Id
			if api.store.Data.VM != instance || len(api.store.Data.Operations) != 2 ||
				len(api.store.Data.Receipts) != 2 || api.store.Data.Reserved != 1 {
				t.Fatal(
					"power requests changed observations or duplicated the operation or reservation",
				)
			}
		})
	}
}
