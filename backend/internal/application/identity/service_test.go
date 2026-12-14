package identity_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

var errAuditDatabaseUnavailable = errors.New("audit database unavailable")

// memoryRepository は実際の Repository と同じくバージョン検査と
// fingerprint の全利用者間での一意性を守るメモリ上の実装である。
type memoryRepository struct {
	mu            sync.Mutex
	users         map[domain.UserID]domain.User
	conflictsLeft int // ErrVersionConflict を返す Save 呼び出しの残り回数
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{users: map[domain.UserID]domain.User{}}
}

func (r *memoryRepository) Add(_ context.Context, user domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.users[user.ID()] = domain.RestoreUser(
		user.ID(),
		user.DisplayName(),
		user.Role(),
		user.SSHKeys(),
		1,
	)

	return nil
}

func (r *memoryRepository) FindByID(_ context.Context, id domain.UserID) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}

	return user, nil
}

func (r *memoryRepository) Save(_ context.Context, user domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.conflictsLeft > 0 {
		r.conflictsLeft--

		return domain.ErrVersionConflict
	}

	if r.users[user.ID()].Version() != user.Version() {
		return domain.ErrVersionConflict
	}

	for _, key := range user.SSHKeys() {
		for id, other := range r.users {
			if id == user.ID() {
				continue
			}

			for _, otherKey := range other.SSHKeys() {
				if otherKey.PublicKey().Fingerprint() == key.PublicKey().Fingerprint() {
					return domain.ErrFingerprintTaken
				}
			}
		}
	}

	r.users[user.ID()] = domain.RestoreUser(
		user.ID(),
		user.DisplayName(),
		user.Role(),
		user.SSHKeys(),
		user.Version()+1,
	)

	return nil
}

type deleteKeyAfterSaveRepository struct {
	domain.Repository

	keyID domain.SSHKeyID
}

func (r deleteKeyAfterSaveRepository) Save(ctx context.Context, user domain.User) error {
	err := r.Repository.Save(ctx, user)
	if err != nil {
		return err
	}

	for _, key := range user.SSHKeys() {
		if key.ID() != r.keyID {
			continue
		}

		persisted, err := r.FindByID(ctx, user.ID())
		if err != nil {
			return err
		}

		_, err = persisted.RemoveSSHKey(r.keyID)
		if err != nil {
			return err
		}

		return r.Repository.Save(ctx, persisted)
	}

	return nil
}

// fakeParser は登録済みの文字列だけを受け付け、それ以外は失敗させる。
type fakeParser struct {
	keys map[string]domain.SSHPublicKey
	errs map[string]error
}

func (p fakeParser) Parse(text string) (domain.SSHPublicKey, error) {
	if err, ok := p.errs[text]; ok {
		return domain.SSHPublicKey{}, err
	}

	if key, ok := p.keys[text]; ok {
		return key, nil
	}

	return domain.SSHPublicKey{}, domain.ErrMalformedKey
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type sequentialIDs struct {
	mu   sync.Mutex
	next int
}

type recordingAuditRecorder struct {
	mu     sync.Mutex
	events []appaudit.Event
	err    error
}

func (r *recordingAuditRecorder) Record(_ context.Context, event *appaudit.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.events = append(r.events, *event)

	return r.err
}

func (r *recordingAuditRecorder) recordedEvents() []appaudit.Event {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]appaudit.Event(nil), r.events...)
}

func (g *sequentialIDs) NewSSHKeyID() domain.SSHKeyID {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.next++

	return domain.SSHKeyID(fmt.Sprintf("key-%d", g.next))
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

type fixture struct {
	service *app.Service
	repo    *memoryRepository
	audit   *recordingAuditRecorder
	alice   appactor.Principal
	bob     appactor.Principal
}

func newFixture(t *testing.T, parser fakeParser) fixture {
	t.Helper()

	repo := newMemoryRepository()

	for _, id := range []domain.UserID{"alice", "bob"} {
		user, err := domain.NewUser(id, string(id), domain.RoleBorrower)
		if err != nil {
			t.Fatal(err)
		}

		err = repo.Add(context.Background(), user)
		if err != nil {
			t.Fatal(err)
		}
	}

	clock := fixedClock{now: time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)}
	audit := &recordingAuditRecorder{}
	logger := slog.New(slog.DiscardHandler)

	return fixture{
		service: app.NewService(
			repo,
			app.NoOrganizations{},
			parser,
			clock,
			&sequentialIDs{next: 0},
			appaudit.NewService(audit, logger),
		),
		repo:  repo,
		audit: audit,
		alice: appactor.Principal{UserID: "alice", Role: "borrower"},
		bob:   appactor.Principal{UserID: "bob", Role: "borrower"},
	}
}

func requireKind(t *testing.T, err error, kind apperror.Kind, code string) {
	t.Helper()

	appErr, ok := apperror.As(err)
	if !ok {
		t.Fatalf("error = %v, want *apperror.Error", err)
	}

	if appErr.Kind != kind || appErr.Code != code {
		t.Fatalf(
			"error = kind %d code %q, want kind %d code %q",
			appErr.Kind,
			appErr.Code,
			kind,
			code,
		)
	}
}

func TestRegisterAndListSSHKeys(t *testing.T) {
	t.Parallel()

	parser := fakeParser{
		keys: map[string]domain.SSHPublicKey{"alice-key": newPublicKey(t)},
		errs: nil,
	}
	env := newFixture(t, parser)

	view, err := env.service.RegisterSSHKey(context.Background(), env.alice, "laptop", "alice-key")
	if err != nil {
		t.Fatal(err)
	}

	if view.ID != "key-1" || view.Name != "laptop" || view.Fingerprint == "" {
		t.Fatalf("view = %+v", view)
	}

	listed, err := env.service.ListSSHKeys(context.Background(), env.alice)
	if err != nil || len(listed) != 1 || listed[0] != view {
		t.Fatalf("listed = %+v, err = %v", listed, err)
	}

	others, err := env.service.ListSSHKeys(context.Background(), env.bob)
	if err != nil || len(others) != 0 {
		t.Fatalf("bob must not see alice's keys: %+v, err = %v", others, err)
	}
}

func TestRegisterSSHKeyReturnsSavedKeyAfterConcurrentDeletion(t *testing.T) {
	t.Parallel()

	key := newPublicKey(t)
	parser := fakeParser{keys: map[string]domain.SSHPublicKey{"k": key}, errs: nil}
	env := newFixture(t, parser)
	service := app.NewService(
		deleteKeyAfterSaveRepository{Repository: env.repo, keyID: "key-1"},
		app.NoOrganizations{},
		parser,
		fixedClock{now: time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)},
		&sequentialIDs{},
		appaudit.NewService(env.audit, slog.New(slog.DiscardHandler)),
	)

	view, err := service.RegisterSSHKey(context.Background(), env.alice, "laptop", "k")
	if err != nil {
		t.Fatal(err)
	}

	wantCreatedAt := time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)
	if view.ID != "key-1" || view.Name != "laptop" || view.Fingerprint != key.Fingerprint() ||
		!view.CreatedAt.Equal(wantCreatedAt) {
		t.Fatalf("view = %+v", view)
	}

	user, err := env.repo.FindByID(context.Background(), domain.UserID(env.alice.UserID))
	if err != nil {
		t.Fatal(err)
	}

	if len(user.SSHKeys()) != 0 {
		t.Fatal("the test repository should remove the key after the successful save")
	}
}

func TestSuccessfulSSHKeyChangesAreAudited(t *testing.T) {
	t.Parallel()

	key := newPublicKey(t)
	env := newFixture(t, fakeParser{keys: map[string]domain.SSHPublicKey{"k": key}})
	registerCtx := appaudit.WithMetadata(context.Background(), appaudit.Metadata{
		RequestID: "register-request",
		SourceIP:  "192.0.2.10",
		Method:    "POST",
	})

	view, err := env.service.RegisterSSHKey(registerCtx, env.alice, "laptop", "k")
	if err != nil {
		t.Fatal(err)
	}

	deleteCtx := appaudit.WithMetadata(context.Background(), appaudit.Metadata{
		RequestID: "delete-request",
		SourceIP:  "192.0.2.10",
		Method:    "DELETE",
	})

	err = env.service.DeleteSSHKey(deleteCtx, env.alice, view.ID)
	if err != nil {
		t.Fatal(err)
	}

	events := env.audit.recordedEvents()
	if len(events) != 2 {
		t.Fatalf("audit events = %d, want 2", len(events))
	}

	for index, want := range []appaudit.Event{
		{
			OccurredAt: time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC),
			RequestID:  "register-request",
			ActorID:    "alice",
			SourceIP:   "192.0.2.10",
			Method:     "POST",
			Action:     "ssh_key.register",
			Target:     "ssh_key/" + key.Fingerprint(),
			Result:     outcome.Success(),
			Reason:     "normal",
		},
		{
			OccurredAt: time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC),
			RequestID:  "delete-request",
			ActorID:    "alice",
			SourceIP:   "192.0.2.10",
			Method:     "DELETE",
			Action:     "ssh_key.delete",
			Target:     "ssh_key/" + key.Fingerprint(),
			Result:     outcome.Success(),
			Reason:     "normal",
		},
	} {
		if events[index] != want {
			t.Errorf("audit event %d = %+v, want %+v", index, events[index], want)
		}
	}
}

func TestRegisterSSHKeyRejectsBadInput(t *testing.T) {
	t.Parallel()

	parser := fakeParser{
		keys: map[string]domain.SSHPublicKey{"good": newPublicKey(t)},
		errs: map[string]error{
			"rsa":     domain.ErrUnsupportedKeyType,
			"private": domain.ErrPrivateKey,
		},
	}

	tests := []struct {
		name     string
		text     string
		keyName  string
		wantCode string
	}{
		{name: "unsupported type", text: "rsa", keyName: "k", wantCode: "ssh_key.unsupported_type"},
		{name: "private key", text: "private", keyName: "k", wantCode: "ssh_key.private_key"},
		{name: "garbage", text: "garbage", keyName: "k", wantCode: "ssh_key.malformed"},
		{name: "empty name", text: "good", keyName: "", wantCode: "ssh_key.invalid_name"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			env := newFixture(t, parser)

			_, err := env.service.RegisterSSHKey(
				context.Background(),
				env.alice,
				test.keyName,
				test.text,
			)
			requireKind(t, err, apperror.KindInvalid, test.wantCode)
		})
	}
}

func TestRegisterSSHKeyEnforcesPerUserLimit(t *testing.T) {
	t.Parallel()

	const temporaryKeyLimit = 10

	keys := make(map[string]domain.SSHPublicKey, temporaryKeyLimit+1)
	for index := range temporaryKeyLimit + 1 {
		keys[fmt.Sprintf("key-%d", index)] = newPublicKey(t)
	}

	env := newFixture(t, fakeParser{keys: keys})

	for index := range temporaryKeyLimit {
		_, err := env.service.RegisterSSHKey(
			context.Background(),
			env.alice,
			fmt.Sprintf("key-%d", index),
			fmt.Sprintf("key-%d", index),
		)
		if err != nil {
			t.Fatalf("register key %d: %v", index, err)
		}
	}

	_, err := env.service.RegisterSSHKey(
		context.Background(),
		env.alice,
		"key-10",
		"key-10",
	)
	requireKind(t, err, apperror.KindConflict, "ssh_key.limit_reached")

	stored, err := env.repo.FindByID(context.Background(), "alice")
	if err != nil || len(stored.SSHKeys()) != temporaryKeyLimit {
		t.Fatalf(
			"stored key count = %d, err = %v; want %d",
			len(stored.SSHKeys()),
			err,
			temporaryKeyLimit,
		)
	}
}

func TestRegisterSSHKeyRejectsDuplicates(t *testing.T) {
	t.Parallel()

	shared := newPublicKey(t)
	parser := fakeParser{keys: map[string]domain.SSHPublicKey{"shared": shared}, errs: nil}
	env := newFixture(t, parser)

	_, err := env.service.RegisterSSHKey(
		context.Background(),
		env.alice,
		"laptop",
		"shared",
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("same user", func(t *testing.T) {
		t.Parallel()

		_, err := env.service.RegisterSSHKey(context.Background(), env.alice, "again", "shared")
		requireKind(t, err, apperror.KindConflict, "ssh_key.already_registered")
	})

	t.Run("another user", func(t *testing.T) {
		t.Parallel()

		_, err := env.service.RegisterSSHKey(context.Background(), env.bob, "mine", "shared")
		requireKind(t, err, apperror.KindConflict, "ssh_key.already_registered")
	})
}

func TestDeleteSSHKey(t *testing.T) {
	t.Parallel()

	parser := fakeParser{keys: map[string]domain.SSHPublicKey{"k": newPublicKey(t)}, errs: nil}
	env := newFixture(t, parser)

	view, err := env.service.RegisterSSHKey(context.Background(), env.alice, "laptop", "k")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("another user's key looks like a missing key", func(t *testing.T) {
		t.Parallel()

		err := env.service.DeleteSSHKey(context.Background(), env.bob, view.ID)
		requireKind(t, err, apperror.KindNotFound, "ssh_key.not_found")
	})

	t.Run("missing key", func(t *testing.T) {
		t.Parallel()

		err := env.service.DeleteSSHKey(context.Background(), env.alice, "no-such-key")
		requireKind(t, err, apperror.KindNotFound, "ssh_key.not_found")
	})

	t.Run("the failed attempt by another user did not delete it", func(t *testing.T) {
		t.Parallel()

		listed, err := env.service.ListSSHKeys(context.Background(), env.alice)
		if err != nil || len(listed) != 1 {
			t.Fatalf("listed = %+v, err = %v", listed, err)
		}
	})
}

func TestDeleteSSHKeyByAnotherUserRecordsRejectionAndKeepsNotFound(t *testing.T) {
	t.Parallel()

	parser := fakeParser{keys: map[string]domain.SSHPublicKey{"k": newPublicKey(t)}, errs: nil}
	env := newFixture(t, parser)

	view, err := env.service.RegisterSSHKey(context.Background(), env.alice, "laptop", "k")
	if err != nil {
		t.Fatal(err)
	}

	env.audit.err = errAuditDatabaseUnavailable
	ctx := appaudit.WithMetadata(context.Background(), appaudit.Metadata{
		RequestID: "request-123",
		SourceIP:  "192.0.2.5",
	})

	err = env.service.DeleteSSHKey(ctx, env.bob, view.ID)
	requireKind(t, err, apperror.KindNotFound, "ssh_key.not_found")

	events := env.audit.recordedEvents()
	if len(events) != 2 {
		t.Fatalf("audit events = %d, want 2", len(events))
	}

	want := appaudit.Event{
		OccurredAt: time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC),
		RequestID:  "request-123",
		ActorID:    "bob",
		SourceIP:   "192.0.2.5",
		Action:     "ssh_key.delete",
		Target:     "ssh_key_id/" + view.ID,
		Result:     outcome.Rejected(),
		Reason:     "ssh_key.not_found",
	}
	if events[1] != want {
		t.Fatalf("audit event = %+v, want %+v", events[1], want)
	}
}

func TestDeleteSSHKeyDenialSanitizesRequestedID(t *testing.T) {
	t.Parallel()

	env := newFixture(t, fakeParser{keys: map[string]domain.SSHPublicKey{}})
	requestedID := "missing\n\x00"
	err := env.service.DeleteSSHKey(context.Background(), env.alice, requestedID)
	requireKind(t, err, apperror.KindNotFound, "ssh_key.not_found")

	events := env.audit.recordedEvents()
	if len(events) != 1 {
		t.Fatalf("audit events = %d, want 1", len(events))
	}

	if strings.ContainsAny(events[0].Target, "\r\n\x00") {
		t.Fatalf("audit target contains control characters: %q", events[0].Target)
	}
}

func TestDeleteSSHKeyByOwner(t *testing.T) {
	t.Parallel()

	parser := fakeParser{keys: map[string]domain.SSHPublicKey{"k": newPublicKey(t)}, errs: nil}
	env := newFixture(t, parser)

	view, err := env.service.RegisterSSHKey(context.Background(), env.alice, "laptop", "k")
	if err != nil {
		t.Fatal(err)
	}

	err = env.service.DeleteSSHKey(context.Background(), env.alice, view.ID)
	if err != nil {
		t.Fatal(err)
	}

	listed, err := env.service.ListSSHKeys(context.Background(), env.alice)
	if err != nil || len(listed) != 0 {
		t.Fatalf("listed = %+v, err = %v", listed, err)
	}
}

func TestDeleteSSHKeyWithRepeatedConflictsPreservesStoredKey(t *testing.T) {
	t.Parallel()

	parser := fakeParser{keys: map[string]domain.SSHPublicKey{"k": newPublicKey(t)}, errs: nil}
	env := newFixture(t, parser)

	view, err := env.service.RegisterSSHKey(context.Background(), env.alice, "laptop", "k")
	if err != nil {
		t.Fatal(err)
	}

	env.repo.conflictsLeft = 100
	err = env.service.DeleteSSHKey(context.Background(), env.alice, view.ID)
	requireKind(t, err, apperror.KindConflict, "request.concurrent_update")

	listed, err := env.service.ListSSHKeys(context.Background(), env.alice)
	if err != nil {
		t.Fatal(err)
	}

	if len(listed) != 1 || listed[0].ID != view.ID {
		t.Fatalf("stored keys after failed delete = %+v, want key %q", listed, view.ID)
	}
}

func TestSaveRetriesAfterVersionConflict(t *testing.T) {
	t.Parallel()

	parser := fakeParser{keys: map[string]domain.SSHPublicKey{"k": newPublicKey(t)}, errs: nil}

	t.Run("recovers from a single conflict", func(t *testing.T) {
		t.Parallel()

		env := newFixture(t, parser)
		env.repo.conflictsLeft = 1

		_, err := env.service.RegisterSSHKey(
			context.Background(),
			env.alice,
			"laptop",
			"k",
		)
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("gives up with a conflict error", func(t *testing.T) {
		t.Parallel()

		env := newFixture(t, parser)
		env.repo.conflictsLeft = 100

		_, err := env.service.RegisterSSHKey(context.Background(), env.alice, "laptop", "k")
		requireKind(t, err, apperror.KindConflict, "request.concurrent_update")
	})
}

func TestUnknownCallerIsUnauthenticated(t *testing.T) {
	t.Parallel()

	env := newFixture(t, fakeParser{keys: nil, errs: nil})
	ghost := appactor.Principal{UserID: "ghost", Role: "borrower"}

	_, err := env.service.ListSSHKeys(context.Background(), ghost)

	appErr, ok := apperror.As(err)
	if !ok || appErr.Kind != apperror.KindUnauthenticated {
		t.Fatalf("error = %v, want unauthenticated", err)
	}
}

func TestPrincipalFromContext(t *testing.T) {
	t.Parallel()

	_, err := appactor.PrincipalFromContext(context.Background())
	if err == nil {
		t.Fatal("empty context must be unauthenticated")
	}

	want := appactor.Principal{UserID: "alice", Role: "borrower"}

	got, err := appactor.PrincipalFromContext(appactor.WithPrincipal(context.Background(), want))
	if err != nil || got != want {
		t.Fatalf("got %+v, err = %v", got, err)
	}
}
