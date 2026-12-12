package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	appoperations "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
)

func TestPersonalInstanceKeys(t *testing.T) {
	t.Parallel()

	api := newVMAPI(t)
	api.store.data.scope = app.Scope{
		Borrower: appoperations.BorrowerData{ID: "alice", Kind: "user"},
	}
	path := "/api/v1/borrowers/alice/instances"
	body := `{"name":"vm","sizeId":"size","templateId":"linux","keyLookupEnabled":false,"sshKeyIds":["not-my-key"]}`
	create := func() *httptest.ResponseRecorder {
		return api.call(t, "alice", http.MethodPost, path, "personal-vm", body)
	}
	api.store.data.offer.Enabled = false

	expectVMStatus(t, create(), 422)

	api.store.data.offer.Enabled = true
	expiry := api.store.data.lease.ExpiresAt
	api.store.data.lease.ExpiresAt = time.Now().Add(-time.Minute)

	expectVMStatus(t, create(), 409)

	api.store.data.lease.ExpiresAt = expiry

	expectVMStatus(t, create(), 202)

	if api.store.data.vm.LookupEnabled ||
		!slices.Equal(api.store.data.keys, []string{"alice-key"}) {
		t.Fatal("keys must come from the borrower even with lookup disabled")
	}
}
