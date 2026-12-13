package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestInstanceQueriesReadTheMigratedInventory(t *testing.T) {
	t.Parallel()

	api := newTestAPI(t)
	session := api.login("dev-alice")

	res := api.as(session, http.MethodGet, "/borrowers/dev-alice/instances", nil)
	if res.status != http.StatusOK {
		t.Fatalf("list status = %d, want 200; body %s", res.status, res.body)
	}

	var list struct {
		Items []json.RawMessage `json:"items"`
	}

	res.json(t, &list)

	if list.Items == nil || len(list.Items) != 0 {
		t.Fatalf("items = %v, want empty array; body %s", list.Items, res.body)
	}

	res = api.as(session, http.MethodGet, "/instances/missing", nil)
	requireProblem(t, res, http.StatusNotFound, "instance.not_found")
}
