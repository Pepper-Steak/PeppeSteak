package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
	prescompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	presoperations "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
	pres "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/publication"
)

type endpointRegistrationStore struct {
	mu        sync.Mutex
	data      endpointRegistrationTx
	conflicts int
}

type endpointRegistrationTx struct {
	lendings   map[appactor.BorrowerReference]app.RegistrationLending
	instances  map[string]app.RegistrationInstance
	names      map[string]domain.NameClaim
	receipts   map[[2]string]app.RegistrationReceipt
	operations map[string]lending.OperationView
	endpoints  map[domain.EndpointID]app.RemovalEndpoint
	sequence   int
	failWrite  bool
}

var errPublicationWrite = errors.New("test publication write failed")

func (s *endpointRegistrationStore) Transact(
	_ context.Context,
	apply func(app.RegistrationTx) error,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx := s.data
	tx.lendings = maps.Clone(tx.lendings)
	tx.names = maps.Clone(tx.names)
	tx.receipts = maps.Clone(tx.receipts)
	tx.operations = maps.Clone(tx.operations)
	tx.endpoints = maps.Clone(tx.endpoints)

	err := apply(&tx)
	if err != nil {
		return err
	}

	if s.conflicts > 0 && len(tx.operations) > len(s.data.operations) {
		s.conflicts--

		return app.ErrConcurrentUpdate
	}

	s.data = tx

	return nil
}

func (tx *endpointRegistrationTx) Lending(
	_ context.Context,
	borrower appactor.BorrowerReference,
) (app.RegistrationLending, error) {
	lease, found := tx.lendings[borrower]
	if !found {
		return lease, apperror.NotFound("lending.not_found")
	}

	return lease, nil
}

func (tx *endpointRegistrationTx) LendingByID(
	_ context.Context,
	id string,
) (app.RegistrationLending, error) {
	for _, lease := range tx.lendings {
		if lease.ID == id {
			return lease, nil
		}
	}

	return app.RegistrationLending{}, apperror.NotFound("lending.not_found")
}

func (tx *endpointRegistrationTx) Endpoint(
	_ context.Context,
	id domain.EndpointID,
) (app.RemovalEndpoint, error) {
	record, found := tx.endpoints[id]
	if !found {
		return record, apperror.NotFound("endpoint.not_found")
	}

	return record, nil
}

func (tx *endpointRegistrationTx) Instance(
	_ context.Context,
	id string,
) (app.RegistrationInstance, error) {
	instance, found := tx.instances[id]
	if !found {
		return instance, apperror.NotFound("instance.not_found")
	}

	return instance, nil
}

func (tx *endpointRegistrationTx) Name(_ context.Context, label string) (domain.NameClaim, error) {
	return tx.names[label], nil
}

func (tx *endpointRegistrationTx) FindReceipt(
	_ context.Context,
	actor, key string,
) (app.RegistrationReceipt, bool, error) {
	receipt, found := tx.receipts[[2]string{actor, key}]

	return receipt, found, nil
}

func (tx *endpointRegistrationTx) FindOperation(
	_ context.Context,
	id string,
) (processmanager.OperationView, bool, error) {
	operation, found := tx.operations[id]

	return operation, found, nil
}

func (tx *endpointRegistrationTx) NewID(kind string) string {
	tx.sequence++

	return fmt.Sprintf("%s-%d", kind, tx.sequence)
}

func (tx *endpointRegistrationTx) Register(_ context.Context, acceptance *app.Registration) error {
	operation := acceptance.Receipt.Operation

	claim, err := domain.RestoreNameClaim(acceptance.Name, operation.LendingID, time.Time{})
	if err != nil {
		return err
	}

	tx.names[acceptance.Name.Name()] = claim
	endpoint := acceptance.Endpoint.Snapshot()
	tx.endpoints[endpoint.ID] = app.RemovalEndpoint{
		Endpoint:  acceptance.Endpoint,
		Borrower:  tx.instances[endpoint.InstanceID].Borrower,
		LendingID: operation.LendingID,
	}
	tx.operations[operation.ID] = operation
	tx.receipts[[2]string{operation.RequestedBy, acceptance.Key}] = acceptance.Receipt

	if acceptance.ReserveQuota {
		tx.reserveName(operation.LendingID)
	}

	if tx.failWrite {
		return errPublicationWrite
	}

	return nil
}

func (tx *endpointRegistrationTx) ScheduleRemoval(
	_ context.Context,
	acceptance *app.EndpointRemoval,
) error {
	id := acceptance.Endpoint.Snapshot().ID
	record := tx.endpoints[id]
	record.Endpoint = acceptance.Endpoint
	tx.endpoints[id] = record
	operation := acceptance.Receipt.Operation
	tx.operations[operation.ID] = operation
	tx.receipts[[2]string{operation.RequestedBy, acceptance.Key}] = acceptance.Receipt

	if tx.failWrite {
		return errPublicationWrite
	}

	return nil
}

func (tx *endpointRegistrationTx) reserveName(lendingID string) {
	for borrower, lease := range tx.lendings {
		if lease.ID != lendingID {
			continue
		}

		quota := *lease.Quota
		quota.Used++
		lease.Quota = &quota
		tx.lendings[borrower] = lease

		return
	}
}

type endpointRegistrationAccess struct {
	memberUntil time.Time
}

func (a *endpointRegistrationAccess) ActingBorrower(
	_ context.Context,
	userID, borrowerID string,
	now time.Time,
) (appactor.BorrowerReference, error) {
	if userID == borrowerID {
		return appactor.BorrowerReference{UserID: userID}, nil
	}

	if userID == "alice" && borrowerID == "team" && now.Before(a.memberUntil) {
		return appactor.BorrowerReference{OrganizationID: borrowerID}, nil
	}

	return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
}

func (*endpointRegistrationAccess) GetMe(
	_ context.Context,
	caller appactor.Principal,
) (identity.MeView, error) {
	role := "borrower"
	if caller.UserID == "owner" {
		role = "owner"
	}

	return identity.MeView{ID: caller.UserID, Role: role}, nil
}

func (*endpointRegistrationAccess) Authenticate(
	_ context.Context,
	token string,
) (appactor.Principal, error) {
	return appactor.Principal{UserID: token, Role: "borrower"}, nil
}

type endpointRegistrationFixture struct {
	api    *apiClient
	store  *endpointRegistrationStore
	access *endpointRegistrationAccess
	now    time.Time
}

func newEndpointRegistrationFixture(t *testing.T) endpointRegistrationFixture {
	t.Helper()

	now := time.Date(2026, time.December, 8, 1, 0, 0, 0, time.UTC)
	alice := appactor.BorrowerReference{UserID: "alice"}
	team := appactor.BorrowerReference{OrganizationID: "team"}
	store := &endpointRegistrationStore{data: endpointRegistrationTx{
		lendings: map[appactor.BorrowerReference]app.RegistrationLending{
			alice: {
				ID:        "alice-lease",
				Borrower:  alice,
				Status:    "active",
				ExpiresAt: now.Add(time.Hour),
				Quota:     &domain.NameQuota{Limit: 1},
			},
			team: {
				ID:        "team-lease",
				Borrower:  team,
				Status:    "active",
				ExpiresAt: now.Add(time.Hour),
				Quota:     &domain.NameQuota{Limit: 1},
			},
		},
		instances: map[string]app.RegistrationInstance{
			"alice-vm": {Borrower: alice, LendingID: "alice-lease"},
			"team-vm":  {Borrower: team, LendingID: "team-lease"},
			"old-vm":   {Borrower: alice, LendingID: "old-lease"},
			"bob-vm": {
				Borrower:  appactor.BorrowerReference{UserID: "bob"},
				LendingID: "alice-lease",
			},
		},
		names:      make(map[string]domain.NameClaim),
		receipts:   make(map[[2]string]app.RegistrationReceipt),
		operations: make(map[string]lending.OperationView),
		endpoints:  make(map[domain.EndpointID]app.RemovalEndpoint),
	}}
	access := &endpointRegistrationAccess{memberUntil: now.Add(time.Hour)}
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
			OperationQueries:         presoperations.NewHandler(operations),
		},
	)
	listener := httptest.NewServer(httpapi.NewHandler(httpapi.Config{
		Server:        server,
		Authenticator: access,
		AllowedOrigin: testOrigin,
		Logger:        slog.New(slog.DiscardHandler),
	}))
	t.Cleanup(listener.Close)

	return endpointRegistrationFixture{
		api:    &apiClient{t: t, server: listener},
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

	f.store.data.names[label] = claim
}
