package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	handler "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
)

var errCatalogRead = errors.New("private catalog failure")

type catalogSession struct{}

func (catalogSession) Authenticate(context.Context, string) (appactor.Principal, error) {
	return appactor.Principal{UserID: "reader", Role: "borrower"}, nil
}

type templateRegistry struct {
	items []domain.Template
	err   error
}

func (r *templateRegistry) ListTemplates(context.Context) ([]domain.Template, error) {
	return r.items, r.err
}

func TestCatalogHTTP(t *testing.T) {
	t.Parallel()

	enabled, err := domain.NewTemplate("on", "Test Linux", true)
	if err != nil {
		t.Fatal(err)
	}

	disabled, err := domain.NewTemplate("off", "Hidden", false)
	if err != nil {
		t.Fatal(err)
	}

	size, err := domain.NewSize(
		&domain.SizeDefinition{
			ID:            "fixture",
			Name:          "Test size",
			CPUCores:      2,
			MemoryMiB:     512,
			StorageGiB:    4,
			NICRateMBps:   1,
			DiskReadMBps:  2,
			DiskWriteMBps: 3,
			DiskReadIOPS:  4,
			DiskWriteIOPS: 5,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	source := &templateRegistry{items: []domain.Template{enabled, disabled}}
	catalog := app.NewCatalog(source, []domain.Size{size})
	client := newCatalogClient(t, catalog)

	for _, testCase := range []struct{ path, want string }{
		{"/catalog/templates", `{"items":[{"id":"on","name":"Test Linux"}]}`},
		{"/catalog/sizes", `{"items":[{"id":"fixture","name":"Test size","cpuCores":2,"memoryMiB":512,"storageGiB":4}]}`},
	} {
		requireProblem(
			t,
			client.raw(http.MethodGet, "/api/v1"+testCase.path, nil, nil),
			http.StatusUnauthorized,
			"auth.unauthenticated",
		)

		res := client.as("fixture", http.MethodGet, testCase.path, nil)
		if res.status != http.StatusOK || res.header.Get("Content-Type") != "application/json" {
			t.Fatalf("%s: status = %d, headers = %v", testCase.path, res.status, res.header)
		}

		var got, want map[string]any
		res.json(t, &got)

		err := json.Unmarshal([]byte(testCase.want), &want)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: body = %s, want %s", testCase.path, res.body, testCase.want)
		}
	}
}

func TestCatalogReadFailure(t *testing.T) {
	t.Parallel()

	client := newCatalogClient(t, app.NewCatalog(&templateRegistry{err: errCatalogRead}, nil))
	failed := client.as("fixture", http.MethodGet, "/catalog/templates", nil)
	requireProblem(t, failed, http.StatusInternalServerError, "internal")

	if strings.Contains(string(failed.body), errCatalogRead.Error()) {
		t.Fatal("response exposed registry error")
	}
}

func newCatalogClient(t *testing.T, catalog *app.Catalog) *apiClient {
	t.Helper()

	server := httptest.NewServer(
		httpapi.NewHandler(
			httpapi.Config{
				Server: httpapi.NewServer(httpapi.Handlers{
					Compute:   handler.NewHandler(catalog),
					Instances: handler.Handler{},
				}),
				Authenticator: catalogSession{},
				AllowedOrigin: testOrigin,
				Logger:        slog.New(slog.DiscardHandler),
			},
		),
	)
	t.Cleanup(server.Close)

	return &apiClient{t: t, server: server}
}
