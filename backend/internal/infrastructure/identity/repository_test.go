package identity_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	infra "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity"
)

// openDatabase は本番と同じ手順でマイグレーション済みの SQLite ファイルを開く（D-35）。
func openDatabase(t *testing.T, path string) *sql.DB {
	t.Helper()

	ctx := context.Background()

	db, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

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

	return db
}

func newRepository(t *testing.T) *infra.Repository {
	t.Helper()

	return infra.NewRepository(
		infra.NewClient(openDatabase(t, filepath.Join(t.TempDir(), "test.db"))),
	)
}

func newPublicKey(t *testing.T) domain.SSHPublicKey {
	t.Helper()

	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	blob := append([]byte{0, 0, 0, 11}, domain.AlgorithmEd25519...)
	blob = append(blob, 0, 0, 0, 32)
	blob = append(blob, pub...)

	key, err := domain.NewSSHPublicKey(domain.AlgorithmEd25519, blob)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

func newUser(t *testing.T, id string) domain.User {
	t.Helper()

	user, err := domain.NewUser(domain.UserID(id), id, domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	return user
}

func TestRepositoryRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newRepository(t)
	now := time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)
	key := newPublicKey(t)

	user := newUser(t, "alice")

	err := user.AddSSHKey("key-1", "laptop", key, now)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Add(ctx, user)
	if err != nil {
		t.Fatal(err)
	}

	got, err := repo.FindByID(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}

	keys := got.SSHKeys()
	if got.Version() != 1 || got.Role() != domain.RoleBorrower || len(keys) != 1 {
		t.Fatalf("got version %d role %s keys %d", got.Version(), got.Role(), len(keys))
	}

	if keys[0].ID() != "key-1" || keys[0].Name() != "laptop" || !keys[0].CreatedAt().Equal(now) {
		t.Errorf("key = %+v", keys[0])
	}

	if keys[0].PublicKey().Fingerprint() != key.Fingerprint() ||
		!bytes.Equal(keys[0].PublicKey().Blob(), key.Blob()) {
		t.Error("stored key differs from the original")
	}
}

func TestRepositorySaveWorksWithNewUserAfterAdd(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newRepository(t)
	user := newUser(t, "alice")

	err := repo.Add(ctx, user)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Save(ctx, user)
	if err != nil {
		t.Fatalf("save newly added user: %v", err)
	}

	stored, err := repo.FindByID(ctx, "alice")
	if err != nil || stored.Version() != user.Version()+1 {
		t.Fatalf("stored version = %d, err = %v; want %d", stored.Version(), err, user.Version()+1)
	}
}

func TestAuditRecorderPersistsRecordsAndEnforcesRetention(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := openDatabase(t, filepath.Join(t.TempDir(), "audit.db"))
	client := infra.NewClient(db)
	recorder := infra.NewAuditRecorder(client)
	occurredAt := time.Now().UTC()
	event := appidentity.AuditEvent{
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

func TestRepositoryFindByIDNotFound(t *testing.T) {
	t.Parallel()

	_, err := newRepository(t).FindByID(context.Background(), "nobody")
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("error = %v, want ErrUserNotFound", err)
	}
}

func TestRepositorySaveAddsAndRemovesKeys(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newRepository(t)

	err := repo.Add(ctx, newUser(t, "alice"))
	if err != nil {
		t.Fatal(err)
	}

	user, err := repo.FindByID(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}

	err = user.AddSSHKey("key-1", "laptop", newPublicKey(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	err = user.AddSSHKey("key-2", "desktop", newPublicKey(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Save(ctx, user)
	if err != nil {
		t.Fatal(err)
	}

	user, err = repo.FindByID(ctx, "alice")
	if err != nil || user.Version() != 2 || len(user.SSHKeys()) != 2 {
		t.Fatalf("after add: version %d keys %d err %v", user.Version(), len(user.SSHKeys()), err)
	}

	_, err = user.RemoveSSHKey("key-1")
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Save(ctx, user)
	if err != nil {
		t.Fatal(err)
	}

	user, err = repo.FindByID(ctx, "alice")
	if err != nil || len(user.SSHKeys()) != 1 || user.SSHKeys()[0].ID() != "key-2" {
		t.Fatalf("after remove: keys %+v err %v", user.SSHKeys(), err)
	}
}

func TestRepositorySaveDetectsVersionConflict(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newRepository(t)

	err := repo.Add(ctx, newUser(t, "alice"))
	if err != nil {
		t.Fatal(err)
	}

	first, err := repo.FindByID(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}

	second, err := repo.FindByID(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}

	err = first.AddSSHKey("key-1", "a", newPublicKey(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	err = second.AddSSHKey("key-2", "b", newPublicKey(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Save(ctx, first)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Save(ctx, second)
	if !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("error = %v, want ErrVersionConflict", err)
	}

	stored, err := repo.FindByID(ctx, "alice")
	if err != nil || len(stored.SSHKeys()) != 1 || stored.SSHKeys()[0].ID() != "key-1" {
		t.Fatalf("the losing writer must not change anything: %+v, err %v", stored.SSHKeys(), err)
	}
}

func TestRepositoryFingerprintIsUniqueAcrossUsers(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newRepository(t)
	shared := newPublicKey(t)

	for _, id := range []string{"alice", "bob"} {
		err := repo.Add(ctx, newUser(t, id))
		if err != nil {
			t.Fatal(err)
		}
	}

	alice, err := repo.FindByID(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}

	err = alice.AddSSHKey("key-a", "a", shared, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Save(ctx, alice)
	if err != nil {
		t.Fatal(err)
	}

	bob, err := repo.FindByID(ctx, "bob")
	if err != nil {
		t.Fatal(err)
	}

	err = bob.AddSSHKey("key-b", "b", shared, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Save(ctx, bob)
	if !errors.Is(err, domain.ErrFingerprintTaken) {
		t.Fatalf("error = %v, want ErrFingerprintTaken", err)
	}

	stored, err := repo.FindByID(ctx, "bob")
	if err != nil || stored.Version() != 1 || len(stored.SSHKeys()) != 0 {
		t.Fatalf(
			"a failed save must roll back completely: version %d keys %d err %v",
			stored.Version(),
			len(stored.SSHKeys()),
			err,
		)
	}
}

func TestRepositoryPreservesSSHKeyIDConstraintError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	repo := newRepository(t)
	for _, id := range []string{"alice", "bob"} {
		err := repo.Add(ctx, newUser(t, id))
		if err != nil {
			t.Fatal(err)
		}
	}

	alice, err := repo.FindByID(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}

	err = alice.AddSSHKey("key-shared-id", "alice key", newPublicKey(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Save(ctx, alice)
	if err != nil {
		t.Fatal(err)
	}

	bob, err := repo.FindByID(ctx, "bob")
	if err != nil {
		t.Fatal(err)
	}

	err = bob.AddSSHKey("key-shared-id", "bob key", newPublicKey(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Save(ctx, bob)
	if err == nil {
		t.Fatal("duplicate SSH key ID succeeded")
	}

	if errors.Is(err, domain.ErrFingerprintTaken) {
		t.Fatalf("SSH key ID constraint was mapped to fingerprint conflict: %v", err)
	}

	if !strings.Contains(err.Error(), "identity_ssh_keys.id") {
		t.Fatalf("error = %v, want the original identity_ssh_keys.id constraint", err)
	}
}

func TestSSHKeyOwnerForeignKey(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := openDatabase(t, filepath.Join(t.TempDir(), "owner.db"))
	repo := infra.NewRepository(infra.NewClient(db))
	user := newUser(t, "alice")

	err := user.AddSSHKey("key-1", "laptop", newPublicKey(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Add(ctx, user)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, "DELETE FROM identity_users WHERE id = 'alice'")
	if err == nil {
		t.Fatal("user deletion left an orphaned SSH key")
	}

	var count int

	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM identity_ssh_keys WHERE user_id = 'alice'").
		Scan(&count)
	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("key count = %d, want 1", count)
	}
}

func TestRepositoryConcurrentRegistrationOfTheSameKey(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newRepository(t)
	shared := newPublicKey(t)

	users := []string{"alice", "bob", "carol", "dave"}
	for _, id := range users {
		err := repo.Add(ctx, newUser(t, id))
		if err != nil {
			t.Fatal(err)
		}
	}

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		success int
	)

	for _, id := range users {
		wg.Go(func() {
			user, err := repo.FindByID(ctx, domain.UserID(id))
			if err != nil {
				t.Error(err)

				return
			}

			err = user.AddSSHKey(
				domain.SSHKeyID("key-"+id),
				id,
				shared,
				time.Now(),
			)
			if err != nil {
				t.Error(err)

				return
			}

			err = repo.Save(ctx, user)

			mu.Lock()
			defer mu.Unlock()

			switch {
			case err == nil:
				success++
			case errors.Is(err, domain.ErrFingerprintTaken):
			default:
				t.Errorf("unexpected error: %v", err)
			}
		})
	}

	wg.Wait()

	if success != 1 {
		t.Fatalf("%d users registered the same key, want exactly 1", success)
	}
}

func TestRepositorySurvivesReopen(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "reopen.db")

	first := openDatabase(t, path)
	repo := infra.NewRepository(infra.NewClient(first))

	user := newUser(t, "alice")

	err := user.AddSSHKey("key-1", "laptop", newPublicKey(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Add(ctx, user)
	if err != nil {
		t.Fatal(err)
	}

	err = first.Close()
	if err != nil {
		t.Fatal(err)
	}

	// 再度開くとマイグレーションも再実行されるが、失敗や二重適用が起きてはならない。
	second := infra.NewRepository(infra.NewClient(openDatabase(t, path)))

	got, err := second.FindByID(ctx, "alice")
	if err != nil || len(got.SSHKeys()) != 1 {
		t.Fatalf("keys %d err %v", len(got.SSHKeys()), err)
	}
}

func TestIdentityMigrationPreservesExistingSSHKeys(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "upgrade.db")

	db, err := database.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	initialSQL, err := os.ReadFile("migrations/0001_init.sql")
	if err != nil {
		t.Fatal(err)
	}

	initial := fstest.MapFS{"0001_init.sql": &fstest.MapFile{Data: initialSQL}}

	err = database.MigrateAll(
		ctx,
		db,
		database.Migration{Scope: infra.MigrationScope, Files: initial},
	)
	if err != nil {
		t.Fatal(err)
	}

	key := newPublicKey(t)

	_, err = db.ExecContext(
		ctx,
		"INSERT INTO identity_users (id, display_name, role, version) VALUES ('alice', 'Alice', 'borrower', 1)",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(
		ctx,
		`INSERT INTO identity_ssh_keys (id, user_id, name, algorithm, key_data, fingerprint, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"key-1",
		"alice",
		"laptop",
		key.Algorithm(),
		key.Blob(),
		key.Fingerprint(),
		time.Now(),
	)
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

	stored, err := infra.NewRepository(infra.NewClient(db)).FindByID(ctx, "alice")
	if err != nil || len(stored.SSHKeys()) != 1 ||
		stored.SSHKeys()[0].PublicKey().Fingerprint() != key.Fingerprint() {
		t.Fatalf("migrated keys = %+v, err = %v", stored.SSHKeys(), err)
	}
}

// TestMigrationsMatchEntSchema はコミット済みの SQL を適用し、Ent に追加変更の有無を確認する。
// 変更が残っていれば、Ent スキーマの変更に対応するマイグレーションが不足している。
func TestMigrationsMatchEntSchema(t *testing.T) {
	t.Parallel()

	db := openDatabase(t, filepath.Join(t.TempDir(), "drift.db"))

	var pending bytes.Buffer

	err := infra.NewClient(db).Schema.WriteTo(context.Background(), &pending)
	if err != nil {
		t.Fatal(err)
	}

	var statements []string

	for line := range strings.SplitSeq(pending.String(), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "PRAGMA") {
			statements = append(statements, line)
		}
	}

	if len(statements) > 0 {
		t.Fatalf(
			"the Ent schema and migrations/*.sql differ. Add a new numbered migration containing:\n%s",
			strings.Join(statements, "\n"),
		)
	}
}
