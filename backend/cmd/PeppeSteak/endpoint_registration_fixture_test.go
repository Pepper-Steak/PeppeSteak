package main

import (
	"context"
	"net/http"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication/publicationtest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
	prescompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	presoperations "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/publication"
)

// endpointSessions は Cookie の値をそのまま利用者 ID として認証する。
type endpointSessions struct{}

func (endpointSessions) Authenticate(_ context.Context, token string) (appactor.Principal, error) {
	return appactor.Principal{UserID: token, Role: "borrower"}, nil
}

type endpointRegistrationFixture struct {
	api    *apiClient
	store  *publicationtest.Store
	access *publicationtest.Access
	now    time.Time
}

func newEndpointRegistrationFixture(t *testing.T) endpointRegistrationFixture {
	t.Helper()

	now := time.Date(2026, time.December, 8, 1, 0, 0, 0, time.UTC)
	store := publicationtest.NewStore(now)
	access := &publicationtest.Access{MemberUntil: now.Add(time.Hour)}
	service := app.NewRegistrations(
		store,
		access,
		appclock.Func(func() time.Time { return now }),
		[]string{"custom"},
	)
	operations := processmanager.NewLegacyQueries(
		access,
		appclock.Func(func() time.Time { return now }),
		service,
	)
	server := httpapi.NewServer(
		httpapi.Handlers{
			Instances:                prescompute.Handler{},
			PublicationRegistrations: pres.NewRegistrationHandler(service),
			OperationQueries:         presoperations.NewHandler(operations, nil),
		},
	)
	client := newTestAPI(t, withAPI(server, endpointSessions{}))

	return endpointRegistrationFixture{
		api:    client,
		store:  store,
		access: access,
		now:    now,
	}
}

func (f *endpointRegistrationFixture) post(actor, borrower, key, body string) response {
	headers := map[string]string{
		"Origin":          testOrigin,
		"Sec-Fetch-Site":  "same-origin",
		"Content-Type":    "application/json",
		"Idempotency-Key": key,
	}
	if actor != "" {
		headers["Cookie"] = httpapi.SessionCookieName + "=" + actor
	}

	return f.api.raw(
		http.MethodPost,
		"/api/v1/borrowers/"+borrower+"/endpoints",
		[]byte(body),
		headers,
	)
}

func (f *endpointRegistrationFixture) claim(
	t *testing.T,
	label, lendingID string,
	status domain.PublicNameStatus,
	coolingUntil time.Time,
) {
	t.Helper()

	name, err := domain.RestorePublicName(label, status)
	if err != nil {
		t.Fatal(err)
	}

	claim, err := domain.RestoreNameClaim(name, lendingID, coolingUntil)
	if err != nil {
		t.Fatal(err)
	}

	f.store.Data.Names[label] = claim
}
