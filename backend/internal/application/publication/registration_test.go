package publication_test

import (
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication/publicationtest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

func registrationNow() time.Time { return time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) }

func newRegistrations(store *publicationtest.Store) *app.Registrations {
	return app.NewRegistrations(
		store,
		&publicationtest.Access{MemberUntil: registrationNow().Add(time.Hour)},
		appclock.Func(registrationNow),
		[]string{"reserved"},
	)
}

func publish(name, instanceID string) app.CreateEndpointCommand {
	return app.CreateEndpointCommand{
		BorrowerID: "alice",
		PublicName: name,
		InstanceID: instanceID,
		Port:       8080,
	}
}

func borrower(id string) appactor.Principal {
	return appactor.Principal{UserID: id, Role: "borrower"}
}

func requireAppCode(t *testing.T, err error, code string) {
	t.Helper()

	problem, ok := apperror.As(err)
	if !ok || problem.Code != code {
		t.Fatalf("err = %v, want code %s", err, code)
	}
}

func TestCreateEndpointAcceptsOnceForTheSameKey(t *testing.T) {
	t.Parallel()

	store := publicationtest.NewStore(registrationNow())
	registrations := newRegistrations(store)

	first, err := registrations.Create(
		t.Context(),
		borrower("alice"),
		"publish-key",
		publish("demo", "alice-vm"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if first.TargetType != processmanager.TargetEndpoint ||
		first.Status != processmanager.StatusPending ||
		first.LendingID != "alice-lease" {
		t.Fatalf("operation = %+v", first)
	}

	again, err := registrations.Create(
		t.Context(),
		borrower("alice"),
		"publish-key",
		publish("demo", "alice-vm"),
	)
	if err != nil || again.ID != first.ID {
		t.Fatalf("replay = %+v, %v, want operation %s", again, err, first.ID)
	}

	alice := appactor.BorrowerReference{UserID: "alice", OrganizationID: ""}
	if len(store.Data.Endpoints) != 1 || store.Data.Lendings[alice].Quota.Used != 1 {
		t.Fatalf(
			"endpoints = %d, quota = %+v",
			len(store.Data.Endpoints),
			store.Data.Lendings[alice].Quota,
		)
	}

	_, err = registrations.Create(
		t.Context(),
		borrower("alice"),
		"publish-key",
		publish("other", "alice-vm"),
	)
	requireAppCode(t, err, apperror.CodeIdempotencyMismatch)
}

func TestCreateEndpointRejections(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		caller  string
		key     string
		command app.CreateEndpointCommand
		code    string
	}{
		{"invalid key", "alice", "short", publish("demo", "alice-vm"), "request.invalid_idempotency_key"},
		{"another borrower", "bob", "publish-key", publish("demo", "alice-vm"), apperror.CodeBorrowerNotFound},
		{"another borrower's VM", "alice", "publish-key", publish("demo", "bob-vm"), apperror.CodeInstanceNotFound},
		{"reserved name", "alice", "publish-key", publish("reserved", "alice-vm"), "public_name.reserved"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			store := publicationtest.NewStore(registrationNow())

			_, err := newRegistrations(
				store,
			).Create(t.Context(), borrower(test.caller), test.key, test.command)
			requireAppCode(t, err, test.code)

			if len(store.Data.Endpoints)+len(store.Data.Receipts)+len(store.Data.Names) != 0 {
				t.Fatal("a rejected request must not save anything")
			}
		})
	}
}

func TestDeleteEndpointHidesOtherBorrowersEndpoints(t *testing.T) {
	t.Parallel()

	store := publicationtest.NewStore(registrationNow())
	registrations := newRegistrations(store)

	created, err := registrations.Create(
		t.Context(),
		borrower("alice"),
		"publish-key",
		publish("demo", "alice-vm"),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = store.ConfirmRegistration(domain.EndpointID(created.TargetID), registrationNow())
	if err != nil {
		t.Fatal(err)
	}

	_, err = registrations.Delete(t.Context(), borrower("bob"), "remove-key", created.TargetID)
	requireAppCode(t, err, "endpoint.not_found")

	removal, err := registrations.Delete(
		t.Context(),
		borrower("alice"),
		"remove-key",
		created.TargetID,
	)
	if err != nil || removal.TargetID != created.TargetID || removal.ID == created.ID {
		t.Fatalf("removal = %+v, %v", removal, err)
	}

	again, err := registrations.Delete(
		t.Context(),
		borrower("alice"),
		"remove-key",
		created.TargetID,
	)
	if err != nil || again.ID != removal.ID {
		t.Fatalf("replay = %+v, %v, want operation %s", again, err, removal.ID)
	}
}

// 競合で取り消した試行の公開名の枠は使われず、読み直した試行だけが保存される。
func TestCreateEndpointRetriesAfterConflict(t *testing.T) {
	t.Parallel()

	store := publicationtest.NewStore(registrationNow())
	store.Conflicts = 2

	_, err := newRegistrations(
		store,
	).Create(t.Context(), borrower("alice"), "publish-key", publish("demo", "alice-vm"))
	if err != nil {
		t.Fatal(err)
	}

	alice := appactor.BorrowerReference{UserID: "alice", OrganizationID: ""}
	if store.Conflicts != 0 || store.Data.Lendings[alice].Quota.Used != 1 ||
		len(store.Data.Endpoints) != 1 {
		t.Fatalf("conflicts left %d, quota %+v", store.Conflicts, store.Data.Lendings[alice].Quota)
	}
}
