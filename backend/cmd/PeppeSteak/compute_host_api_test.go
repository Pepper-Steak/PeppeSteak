package main

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
)

const (
	hostPath        = "/admin/compute-hosts"
	hostCapacityMin = `{"capacity":{"cpuCores":4,"memoryMiB":8192,"storageGiB":100}}`
)

type computeHostAPI struct {
	lendingAPI

	hosts *lendingtest.HostStore
}

func newComputeHostAPI(t *testing.T) computeHostAPI {
	t.Helper()

	store := lendingtest.NewHostStore()

	resources := func(cpu, memory, storage int) domain.HostResources {
		value, err := domain.NewHostResources(cpu, memory, storage)
		if err != nil {
			t.Fatal(err)
		}

		return value
	}

	host, err := domain.RestoreHost("host-1", "9020", resources(16, 28672, 400), false, 1)
	if err != nil {
		t.Fatal(err)
	}

	store.Hosts[host.ID()] = host
	store.Allocations[host.ID()] = resources(4, 8192, 100)

	percent := 61.5
	firewall := true
	store.Observations[host.ID()] = domain.HostObservation{
		Reachable:           true,
		StorageUsagePercent: &percent,
		FirewallEnabled:     &firewall,
		ObservedAt:          time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	access := &lendingtest.Access{
		Profiles: map[string]identity.MeView{
			"dev-owner": {ID: "dev-owner", Role: "owner"},
			"dev-alice": {ID: "dev-alice", Role: "borrower"},
		},
		Borrowers:   map[string]appactor.BorrowerReference{},
		Memberships: map[string][]lendingtest.Membership{},
	}
	clock := &lendingtest.Clock{Time: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)}
	service := app.NewHostService(store, access, clock, nil)
	client := newTestAPI(t, withHosts(service))

	return computeHostAPI{
		client: client, store: nil, access: access,
		owner: client.login("dev-owner"), alice: client.login("dev-alice"), bob: "",
		hosts: store,
	}
}

func TestComputeHostAPIList(t *testing.T) {
	t.Parallel()

	api := newComputeHostAPI(t)

	res := api.request(api.owner, http.MethodGet, hostPath, "", "")

	var list openapi.ComputeHostList

	res.json(t, &list)

	if res.status != http.StatusOK || len(list.Items) != 1 {
		t.Fatalf("list = %d %s", res.status, res.body)
	}

	host := list.Items[0]
	if host.Id != "host-1" || host.Name != "9020" || host.Status != openapi.Online ||
		host.Capacity != (openapi.ComputeResources{CpuCores: 16, MemoryMiB: 28672, StorageGiB: 400}) ||
		host.Allocated != (openapi.ComputeResources{CpuCores: 4, MemoryMiB: 8192, StorageGiB: 100}) ||
		host.StorageUsagePercent == nil || *host.StorageUsagePercent != 61.5 ||
		host.DatacenterFirewallEnabled == nil || !*host.DatacenterFirewallEnabled ||
		host.ObservedAt == nil {
		t.Fatalf("host = %+v", host)
	}
}

func TestComputeHostAPIListWithoutObservation(t *testing.T) {
	t.Parallel()

	api := newComputeHostAPI(t)
	delete(api.hosts.Observations, "host-1")

	res := api.request(api.owner, http.MethodGet, hostPath, "", "")
	if res.status != http.StatusOK ||
		!bytes.Contains(res.body, []byte(`"observedAt":null`)) ||
		!bytes.Contains(res.body, []byte(`"status":"unreachable"`)) {
		t.Fatalf("list = %d %s", res.status, res.body)
	}
}

func TestComputeHostAPIUpdate(t *testing.T) {
	t.Parallel()

	api := newComputeHostAPI(t)
	path := hostPath + "/host-1"

	res := api.request(api.owner, http.MethodPatch, path, hostCapacityMin, "")

	var updated openapi.ComputeHost

	res.json(t, &updated)

	if res.status != http.StatusOK ||
		updated.Capacity != (openapi.ComputeResources{CpuCores: 4, MemoryMiB: 8192, StorageGiB: 100}) ||
		updated.Status != openapi.Online {
		t.Fatalf("capacity = %d %s", res.status, res.body)
	}

	res = api.request(api.owner, http.MethodPatch, path, `{"maintenance":true}`, "")

	res.json(t, &updated)

	if res.status != http.StatusOK || updated.Status != openapi.Maintenance ||
		updated.Capacity.CpuCores != 4 {
		t.Fatalf("maintenance = %d %s", res.status, res.body)
	}

	res = api.request(api.owner, http.MethodPatch, path, `{"maintenance":false}`, "")

	res.json(t, &updated)

	if res.status != http.StatusOK || updated.Status != openapi.Online {
		t.Fatalf("clear = %d %s", res.status, res.body)
	}
}

func TestComputeHostAPIAuthentication(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name               string
		method, path, body string
	}{
		{"list", http.MethodGet, hostPath, ""},
		{"update", http.MethodPatch, hostPath + "/host-1", hostCapacityMin},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			api := newComputeHostAPI(t)
			requireProblem(
				t,
				api.request("", test.method, test.path, test.body, ""),
				http.StatusUnauthorized,
				"auth.unauthenticated",
			)
			requireProblem(
				t,
				api.request(api.alice, test.method, test.path, test.body, ""),
				http.StatusForbidden,
				"auth.owner_required",
			)

			if api.hosts.Hosts["host-1"].Version() != 1 {
				t.Fatal("forbidden update changed the host")
			}
		})
	}
}

func TestComputeHostAPIErrors(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		path   string
		body   string
		status int
		code   string
		field  string
	}{
		{"unknown host", "/host-9", hostCapacityMin, http.StatusNotFound, "compute_host.not_found", ""},
		{
			"below cpu", "/host-1", `{"capacity":{"cpuCores":3,"memoryMiB":8192,"storageGiB":100}}`,
			http.StatusConflict, "compute_host.capacity_below_allocated", "",
		},
		{
			"below memory", "/host-1", `{"capacity":{"cpuCores":4,"memoryMiB":8191,"storageGiB":100}}`,
			http.StatusConflict, "compute_host.capacity_below_allocated", "",
		},
		{
			"below storage", "/host-1", `{"capacity":{"cpuCores":4,"memoryMiB":8192,"storageGiB":99}}`,
			http.StatusConflict, "compute_host.capacity_below_allocated", "",
		},
		{
			"negative", "/host-1", `{"capacity":{"cpuCores":-1,"memoryMiB":8192,"storageGiB":100}}`,
			http.StatusUnprocessableEntity, "compute_host.invalid_capacity", "",
		},
		{
			"empty body", "/host-1", `{}`,
			http.StatusUnprocessableEntity, "compute_host.no_changes", "",
		},
		{
			"capacity without storage", "/host-1", `{"capacity":{"cpuCores":4,"memoryMiB":8192}}`,
			http.StatusUnprocessableEntity, "request.required_field",
			"capacity.storageGiB",
		},
		{
			"null capacity", "/host-1", `{"capacity":null}`,
			http.StatusUnprocessableEntity, "request.required_field",
			"capacity.cpuCores",
		},
		{
			"null maintenance", "/host-1", `{"maintenance":null}`,
			http.StatusUnprocessableEntity, "request.required_field",
			"maintenance",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			api := newComputeHostAPI(t)
			res := api.request(api.owner, http.MethodPatch, hostPath+test.path, test.body, "")

			problem := requireProblem(t, res, test.status, test.code)
			if test.field != "" &&
				(len(problem.Errors) != 1 || problem.Errors[0].Field != test.field) {
				t.Fatalf("problem fields = %+v, want only %q", problem.Errors, test.field)
			}

			stored := api.hosts.Hosts["host-1"]
			if stored.Version() != 1 || stored.Capacity().CPUCores() != 16 {
				t.Fatalf("rejected requests changed the host: %+v", stored)
			}
		})
	}
}

func TestComputeHostAPIWithoutStoreIsNotImplemented(t *testing.T) {
	t.Parallel()

	client := newTestAPI(t)
	session := client.login("dev-owner")

	for _, test := range []struct {
		name         string
		method, path string
		body         string
	}{
		{"list", http.MethodGet, hostPath, ""},
		{"update", http.MethodPatch, hostPath + "/host-1", hostCapacityMin},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			res := client.raw(
				test.method,
				"/api/v1"+test.path,
				[]byte(test.body),
				map[string]string{
					"Cookie": "__Host-session=" + session, "Origin": testOrigin,
					"Sec-Fetch-Site": "same-origin", "Content-Type": "application/json",
				},
			)
			requireProblem(t, res, http.StatusNotImplemented, "api.not_implemented")
		})
	}
}
