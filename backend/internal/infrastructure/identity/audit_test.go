package identity_test

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	infra "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity"
)

func openDatabaseBeforeRetentionMigration(t *testing.T) *sql.DB {
	t.Helper()

	db, err := database.Open(context.Background(), filepath.Join(t.TempDir(), "legacy-audit.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	allMigrations, err := infra.Migrations()
	if err != nil {
		t.Fatal(err)
	}

	legacyMigrations := fstest.MapFS{}

	for _, name := range []string{
		"0001_init.sql",
		"0002_ssh_key_owner.sql",
		"0003_identity_audit_records.sql",
		"0004_identity_audit_record_retention.sql",
	} {
		contents, readErr := fs.ReadFile(allMigrations, name)
		if readErr != nil {
			t.Fatal(readErr)
		}

		legacyMigrations[name] = &fstest.MapFile{Data: contents}
	}

	err = database.MigrateAll(
		context.Background(),
		db,
		database.Migration{Scope: infra.MigrationScope, Files: legacyMigrations},
	)
	if err != nil {
		t.Fatal(err)
	}

	return db
}

func TestAuditRecorderPersistsRecordsAndEnforcesRetention(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := openDatabase(t, filepath.Join(t.TempDir(), "audit.db"))
	recorder := infra.NewAuditRecorder(db)
	occurredAt := time.Now().UTC()
	event := appaudit.Event{
		OccurredAt: occurredAt,
		RequestID:  "request-123",
		ActorID:    "alice",
		SourceIP:   "192.0.2.5",
		Method:     "POST",
		Action:     "csrf.denied",
		Target:     "/api/v1/ssh-keys",
		Result:     outcome.Denied(),
		Reason:     "csrf.origin_mismatch",
	}

	err := recorder.Record(ctx, &event)
	if err != nil {
		t.Fatal(err)
	}

	var (
		storedAt               time.Time
		requestID, actorID     string
		sourceIP, method       string
		action, target, result string
		reason                 string
	)

	err = db.QueryRowContext(ctx, `SELECT occurred_at, request_id, actor_id, source_ip, method,
		action, target, result, reason FROM identity_audit_records`).
		Scan(&storedAt, &requestID, &actorID, &sourceIP, &method, &action, &target, &result, &reason)
	if err != nil {
		t.Fatal(err)
	}

	if !storedAt.Equal(occurredAt) ||
		requestID != event.RequestID ||
		actorID != event.ActorID ||
		sourceIP != event.SourceIP ||
		method != event.Method ||
		action != event.Action ||
		target != event.Target ||
		result != event.Result.String() ||
		reason != event.Reason {
		t.Fatalf(
			"stored audit event differs: %s %s %s %s %s %s %s %s %s",
			storedAt,
			requestID,
			actorID,
			sourceIP,
			method,
			action,
			target,
			result,
			reason,
		)
	}

	_, err = db.ExecContext(
		ctx,
		`UPDATE identity_audit_records SET reason = 'changed' WHERE request_id = ?`,
		event.RequestID,
	)
	if err == nil {
		t.Fatal("audit record update succeeded")
	}

	_, err = db.ExecContext(
		ctx,
		`DELETE FROM identity_audit_records WHERE request_id = ?`,
		event.RequestID,
	)
	if err == nil {
		t.Fatal("recent audit record deletion succeeded")
	}

	expiredEvent := event
	expiredEvent.OccurredAt = occurredAt.AddDate(-1, -1, 0)
	expiredEvent.RequestID = "expired-request"

	err = recorder.Record(ctx, &expiredEvent)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(
		ctx,
		`DELETE FROM identity_audit_records WHERE request_id = ?`,
		expiredEvent.RequestID,
	)
	if err != nil {
		t.Fatalf("expired audit record deletion failed: %v", err)
	}

	retentionBoundary := time.Now().UTC().AddDate(-1, 0, 0)
	justExpired := event
	justExpired.OccurredAt = retentionBoundary.Add(-2 * time.Minute).Truncate(time.Second)
	justExpired.RequestID = "just-expired-request"

	err = recorder.Record(ctx, &justExpired)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(
		ctx,
		`DELETE FROM identity_audit_records WHERE request_id = ?`,
		justExpired.RequestID,
	)
	if err != nil {
		t.Fatalf("record two minutes older than the retention boundary was not deletable: %v", err)
	}

	stillRetained := event
	stillRetained.OccurredAt = retentionBoundary.Add(2 * time.Minute).Truncate(time.Second)
	stillRetained.RequestID = "still-retained-request"

	err = recorder.Record(ctx, &stillRetained)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(
		ctx,
		`DELETE FROM identity_audit_records WHERE request_id = ?`,
		stillRetained.RequestID,
	)
	if err == nil {
		t.Fatal("record two minutes newer than the retention boundary was deleted")
	}
}

func TestAuditRetentionMigrationNormalizesLegacyTimeStrings(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := openDatabaseBeforeRetentionMigration(t)
	legacyTime := time.Now().UTC().AddDate(-1, 0, 0).Add(-2 * time.Minute).Truncate(time.Second)
	legacyValue := legacyTime.Format("2006-01-02 15:04:05 -0700 MST")

	_, err := db.ExecContext(ctx, `INSERT INTO identity_audit_records
		(occurred_at, request_id, action, result, reason) VALUES (?, ?, ?, ?, ?)`,
		legacyValue, "legacy-time", "auth.denied", "denied", "auth.invalid_session")
	if err != nil {
		t.Fatal(err)
	}

	migrations, err := infra.Migrations()
	if err != nil {
		t.Fatal(err)
	}

	err = database.MigrateAll(
		ctx,
		db,
		database.Migration{Scope: infra.MigrationScope, Files: migrations},
	)
	if err != nil {
		t.Fatal(err)
	}

	var normalized string

	err = db.QueryRowContext(
		ctx,
		`SELECT occurred_at FROM identity_audit_records WHERE request_id = ?`,
		"legacy-time",
	).Scan(&normalized)
	if err != nil {
		t.Fatal(err)
	}

	if want := legacyTime.Format("2006-01-02T15:04:05Z"); normalized != want {
		t.Fatalf("normalized timestamp = %q, want %q", normalized, want)
	}

	_, err = db.ExecContext(
		ctx,
		`DELETE FROM identity_audit_records WHERE request_id = ?`,
		"legacy-time",
	)
	if err != nil {
		t.Fatalf("expired legacy timestamp was not deletable: %v", err)
	}
}
