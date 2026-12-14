package identity_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	infra "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity"
)

// openDatabase は本番と同じ手順でマイグレーション済みの SQLite ファイルを開く。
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

	return infra.NewRepository(openDatabase(t, filepath.Join(t.TempDir(), "test.db")))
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

// 同じ ID の利用者の追加は版の競合にし、最初の利用者を書き換えない。
func TestRepositoryAddRejectsDuplicateID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := newRepository(t)
	now := time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)

	link := func(user *domain.User, id domain.ExternalIdentityID, subject string) {
		t.Helper()

		identity, err := domain.NewExternalIdentity(
			id,
			"https://issuer.example",
			subject,
			"Alice",
			now,
		)
		if err != nil {
			t.Fatal(err)
		}

		err = user.LinkExternalIdentity(identity)
		if err != nil {
			t.Fatal(err)
		}
	}

	first := newUser(t, "alice")
	link(&first, "link-1", "first-subject")

	err := first.AddSSHKey("key-1", "laptop", newPublicKey(t), now)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Add(ctx, first)
	if err != nil {
		t.Fatal(err)
	}

	second, err := domain.NewUser("alice", "Another Alice", domain.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	link(&second, "link-2", "second-subject")

	err = second.AddSSHKey("key-2", "desktop", newPublicKey(t), now)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Add(ctx, second)
	if !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("duplicate add = %v, want domain.ErrVersionConflict", err)
	}

	stored, err := repo.FindByID(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}

	keys := stored.SSHKeys()
	identities := stored.ExternalIdentities()

	if stored.DisplayName() != "alice" || len(keys) != 1 || keys[0].ID() != "key-1" ||
		len(identities) != 1 || identities[0].ID() != "link-1" {
		t.Fatalf(
			"stored = %q with %d keys and %d identities, want the first user unchanged",
			stored.DisplayName(),
			len(keys),
			len(identities),
		)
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
	repo := infra.NewRepository(db)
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
	repo := infra.NewRepository(first)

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
	second := infra.NewRepository(openDatabase(t, path))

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

	stored, err := infra.NewRepository(db).FindByID(ctx, "alice")
	if err != nil || len(stored.SSHKeys()) != 1 ||
		stored.SSHKeys()[0].PublicKey().Fingerprint() != key.Fingerprint() {
		t.Fatalf("migrated keys = %+v, err = %v", stored.SSHKeys(), err)
	}
}

// 利用者の集約は、どちらの保存先から読み書きしても公開鍵と外部 ID をともに保つ。
func TestUserAggregateKeepsKeysAndIdentitiesThroughBothStores(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := openDatabase(t, filepath.Join(t.TempDir(), "aggregate.db"))
	repo := infra.NewRepository(db)
	management := infra.NewManagementStore(db)
	now := time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)

	user := newUser(t, "alice")

	link, err := domain.NewExternalIdentity(
		"link-1",
		"https://issuer.example",
		"subject",
		"Alice",
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = user.LinkExternalIdentity(link)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Add(ctx, user)
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := repo.FindByID(ctx, "alice")
	if err != nil || len(loaded.ExternalIdentities()) != 1 {
		t.Fatalf(
			"repository load = %d identities, %v; want the linked identity",
			len(loaded.ExternalIdentities()),
			err,
		)
	}

	err = loaded.AddSSHKey("key-1", "laptop", newPublicKey(t), now)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Save(ctx, loaded)
	if err != nil {
		t.Fatal(err)
	}

	err = management.Transact(ctx, func(tx app.ManagementTransaction) error {
		account, findErr := tx.FindUser(ctx, "alice")
		if findErr != nil {
			return findErr
		}

		if len(account.SSHKeys()) != 1 || len(account.ExternalIdentities()) != 1 {
			t.Errorf(
				"management load = %d keys, %d identities",
				len(account.SSHKeys()),
				len(account.ExternalIdentities()),
			)
		}

		second, linkErr := domain.NewExternalIdentity(
			"link-2",
			"https://other.example",
			"subject",
			"Alice",
			now,
		)
		if linkErr != nil {
			return linkErr
		}

		linkErr = account.LinkExternalIdentity(second)
		if linkErr != nil {
			return linkErr
		}

		return tx.SaveUser(ctx, account)
	})
	if err != nil {
		t.Fatal(err)
	}

	saved, err := repo.FindByID(ctx, "alice")
	if err != nil || len(saved.SSHKeys()) != 1 || len(saved.ExternalIdentities()) != 2 {
		t.Fatalf("after management save: %d keys, %d identities, %v",
			len(saved.SSHKeys()), len(saved.ExternalIdentities()), err)
	}
}
