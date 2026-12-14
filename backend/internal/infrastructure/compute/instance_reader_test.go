package compute_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

const insertInstance = `INSERT INTO compute_instances (
	id, name, borrower_kind, borrower_id, lending_id, template_id, size_id, ip_address,
	lifecycle, desired_state, observed_state, observed_at, key_lookup_enabled, login_user,
	host_key_fingerprint, created_at, deleted_at, version
) VALUES (?, ?, ?, ?, 'lending-1', 'tmpl', 'small', ?, ?, 'running', 'unknown', ?, 1, ?, ?, ?, ?, 1)`

type fixture struct {
	id, kind, borrowerID, ip, lifecycle string
	observedAt                          any
	loginUser, fingerprint              string
	createdAt                           string
	deletedAt                           any
}

func newDB(t *testing.T) *sql.DB {
	t.Helper()

	ctx := context.Background()

	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "compute.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	files, err := compute.Migrations()
	if err != nil {
		t.Fatal(err)
	}

	err = database.MigrateAll(
		ctx,
		db,
		database.Migration{Scope: compute.MigrationScope, Files: files},
	)
	if err != nil {
		t.Fatal(err)
	}

	return db
}

func insert(t *testing.T, db *sql.DB, row *fixture) error {
	t.Helper()

	if row.lifecycle == "" {
		row.lifecycle = "ready"
	}

	if row.createdAt == "" {
		row.createdAt = "2026-01-01T00:00:00.000000000Z"
	}

	_, err := db.ExecContext(
		context.Background(), insertInstance,
		row.id, "name-"+row.id, row.kind, row.borrowerID, row.ip, row.lifecycle,
		row.observedAt, row.loginUser, row.fingerprint, row.createdAt, row.deletedAt,
	)

	return err //nolint:wrapcheck // tests inspect the raw constraint error
}

func mustInsert(t *testing.T, db *sql.DB, row *fixture) {
	t.Helper()

	err := insert(t, db, row)
	if err != nil {
		t.Fatal(err)
	}
}

func TestListInstancesFiltersBorrowerAndOrders(t *testing.T) {
	t.Parallel()

	db := newDB(t)
	mustInsert(
		t,
		db,
		&fixture{
			id:         "b",
			kind:       "user",
			borrowerID: "same",
			createdAt:  "2026-01-02T00:00:00.000000000Z",
		},
	)
	mustInsert(t, db, &fixture{
		id: "a", kind: "user", borrowerID: "same", createdAt: "2026-01-01T00:00:00.000000000Z",
		observedAt: "2026-01-03T00:00:00.000000000Z",
	})
	mustInsert(
		t,
		db,
		&fixture{
			id:         "c",
			kind:       "user",
			borrowerID: "same",
			createdAt:  "2026-01-02T00:00:00.000000000Z",
		},
	)
	mustInsert(t, db, &fixture{id: "org", kind: "organization", borrowerID: "same"})
	mustInsert(t, db, &fixture{id: "other", kind: "user", borrowerID: "other"})
	mustInsert(
		t,
		db,
		&fixture{
			id:         "gone",
			kind:       "user",
			borrowerID: "same",
			deletedAt:  "2026-01-05T00:00:00.000000000Z",
		},
	)

	reader := compute.NewInstanceReader(db, compute.BastionSettings{})

	views, err := reader.ListInstances(
		context.Background(),
		appactor.BorrowerReference{UserID: "same"},
	)
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]string, 0, len(views))

	for index := range views {
		ids = append(ids, views[index].ID)
	}

	if len(ids) != 3 || ids[0] != "a" || ids[1] != "b" || ids[2] != "c" {
		t.Fatalf("ids = %v, want [a b c]", ids)
	}

	if views[0].ObservedAt.IsZero() || !views[1].ObservedAt.IsZero() {
		t.Fatalf("observed_at = %v / %v", views[0].ObservedAt, views[1].ObservedAt)
	}

	if views[0].Borrower != (appactor.BorrowerReference{UserID: "same"}) ||
		!views[0].KeyLookupEnabled ||
		!views[0].CreatedAt.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected view %+v", views[0])
	}

	orgViews, err := reader.ListInstances(
		context.Background(), appactor.BorrowerReference{OrganizationID: "same"},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(orgViews) != 1 || orgViews[0].ID != "org" ||
		orgViews[0].Borrower != (appactor.BorrowerReference{OrganizationID: "same"}) {
		t.Fatalf("org views = %+v", orgViews)
	}
}

func TestListInstancesOrdersBySubSecondTime(t *testing.T) {
	t.Parallel()

	db := newDB(t)

	for _, row := range []struct{ id, createdAt string }{
		{"w", "2026-01-01T00:00:00.500000000Z"},
		{"y", "2026-01-01T00:00:00.100000000Z"},
		{"z", "2026-01-01T00:00:00.000000000Z"},
		{"x", "2026-01-01T00:00:00.120000000Z"},
	} {
		mustInsert(
			t, db,
			&fixture{id: row.id, kind: "user", borrowerID: "same", createdAt: row.createdAt},
		)
	}

	views, err := compute.NewInstanceReader(db, compute.BastionSettings{}).ListInstances(
		context.Background(), appactor.BorrowerReference{UserID: "same"},
	)
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]string, 0, len(views))

	for index := range views {
		ids = append(ids, views[index].ID)
	}

	if len(ids) != 4 || ids[0] != "z" || ids[1] != "y" || ids[2] != "x" || ids[3] != "w" {
		t.Fatalf("ids = %v, want [z y x w]", ids)
	}
}

func TestListInstancesReturnsEmptySlice(t *testing.T) {
	t.Parallel()

	reader := compute.NewInstanceReader(newDB(t), compute.BastionSettings{})

	views, err := reader.ListInstances(
		context.Background(),
		appactor.BorrowerReference{UserID: "nobody"},
	)
	if err != nil {
		t.Fatal(err)
	}

	if views == nil || len(views) != 0 {
		t.Fatalf("views = %#v, want empty non-nil", views)
	}
}

func requireNotFound(t *testing.T, err error) {
	t.Helper()

	problem, ok := apperror.As(err)
	if !ok || problem.Kind != apperror.KindNotFound || problem.Code != "instance.not_found" {
		t.Fatalf("err = %v, want instance.not_found", err)
	}
}

func TestFindInstanceHidesMissingAndDeleted(t *testing.T) {
	t.Parallel()

	db := newDB(t)
	mustInsert(t, db, &fixture{id: "vm", kind: "user", borrowerID: "alice"})
	mustInsert(
		t,
		db,
		&fixture{
			id:         "gone",
			kind:       "user",
			borrowerID: "alice",
			deletedAt:  "2026-01-05T00:00:00.000000000Z",
		},
	)

	reader := compute.NewInstanceReader(db, compute.BastionSettings{})

	view, err := reader.FindInstance(context.Background(), "vm")
	if err != nil || view.ID != "vm" {
		t.Fatalf("view = %+v, err = %v", view, err)
	}

	for _, testCase := range []struct {
		name string
		id   string
	}{
		{name: "missing", id: "missing"},
		{name: "deleted", id: "gone"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := reader.FindInstance(context.Background(), testCase.id)
			requireNotFound(t, err)

			_, err = reader.ReadConnection(context.Background(), testCase.id)
			requireNotFound(t, err)
		})
	}
}

func TestReadConnectionAddressAndStatus(t *testing.T) {
	t.Parallel()

	bastion := compute.BastionSettings{
		Host:        "bastion.example.test",
		Port:        22,
		User:        "jump",
		Fingerprint: "SHA256:b",
	}

	tests := []struct {
		name        string
		bastion     compute.BastionSettings
		lifecycle   string
		fingerprint string
		wantAddress string
		wantStatus  domain.ConnectionStatus
	}{
		{"creating hides reserved IP", bastion, "creating", "", "", domain.Preparing},
		{"deleting hides IP", bastion, "deleting", "SHA256:v", "", domain.Preparing},
		{
			"first boot without host key",
			bastion,
			"awaiting_first_boot",
			"",
			"10.0.0.5",
			domain.HostKeyUnknown,
		},
		{"ready with host key", bastion, "ready", "SHA256:v", "10.0.0.5", domain.ConnectionReady},
		{
			"bastion unset",
			compute.BastionSettings{},
			"ready",
			"SHA256:v",
			"10.0.0.5",
			domain.Preparing,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)
			mustInsert(t, db, &fixture{
				id: "vm", kind: "user", borrowerID: "alice", ip: "10.0.0.5",
				lifecycle: test.lifecycle, loginUser: "ubuntu", fingerprint: test.fingerprint,
			})

			details, err := compute.NewInstanceReader(db, test.bastion).
				ReadConnection(context.Background(), "vm")
			if err != nil {
				t.Fatal(err)
			}

			if details.InstanceAddress != test.wantAddress || details.InstanceUser != "ubuntu" ||
				details.InstanceFingerprint != test.fingerprint || details.Status() != test.wantStatus {
				t.Fatalf("details = %+v, status %s", details, details.Status())
			}
		})
	}
}

func TestSchemaRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	db := newDB(t)

	err := insert(t, db, &fixture{id: "x", kind: "user", borrowerID: "a", lifecycle: "bogus"})
	if err == nil {
		t.Fatal("invalid lifecycle accepted")
	}

	err = insert(t, db, &fixture{id: "y", kind: "team", borrowerID: "a"})
	if err == nil {
		t.Fatal("invalid borrower kind accepted")
	}

	for _, form := range []string{"2026-01-01T00:00:00Z", "2026-01-01T00:00:00.5Z"} {
		t.Run(form, func(t *testing.T) {
			t.Parallel()

			caseDB := newDB(t)

			createdErr := insert(t, caseDB, &fixture{
				id: "t1", kind: "user", borrowerID: "a", createdAt: form,
			})
			if createdErr == nil {
				t.Fatalf("created_at %q accepted", form)
			}

			observedErr := insert(t, caseDB, &fixture{
				id: "t2", kind: "user", borrowerID: "a", observedAt: form,
			})
			if observedErr == nil {
				t.Fatalf("observed_at %q accepted", form)
			}

			deletedErr := insert(t, caseDB, &fixture{
				id: "t3", kind: "user", borrowerID: "a", deletedAt: form,
			})
			if deletedErr == nil {
				t.Fatalf("deleted_at %q accepted", form)
			}
		})
	}

	err = insert(t, db, &fixture{id: "ok", kind: "user", borrowerID: "a"})
	if err != nil {
		t.Fatalf("fixed-length times with NULL observed_at/deleted_at rejected: %v", err)
	}
}
