package identity_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

func newKey(t *testing.T) identity.SSHPublicKey {
	t.Helper()

	key, err := identity.NewSSHPublicKey(identity.AlgorithmEd25519, ed25519Blob(t))
	if err != nil {
		t.Fatal(err)
	}

	return key
}

func newBorrower(t *testing.T) identity.User {
	t.Helper()

	user, err := identity.NewUser("user-1", "Alice", identity.RoleBorrower)
	if err != nil {
		t.Fatal(err)
	}

	return user
}

func TestNewUserRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		id          identity.UserID
		displayName string
		role        identity.Role
	}{
		{name: "empty id", id: "", displayName: "Alice", role: identity.RoleBorrower},
		{name: "empty display name", id: "u", displayName: "", role: identity.RoleBorrower},
		{name: "unknown role", id: "u", displayName: "Alice", role: "admin"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := identity.NewUser(test.id, test.displayName, test.role)
			if !errors.Is(err, identity.ErrInvalidUser) {
				t.Fatalf("error = %v, want ErrInvalidUser", err)
			}
		})
	}
}

func TestAddSSHKey(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)

	t.Run("registers a key", func(t *testing.T) {
		t.Parallel()

		user := newBorrower(t)
		key := newKey(t)

		err := user.AddSSHKey("key-1", "laptop", key, now)
		if err != nil {
			t.Fatal(err)
		}

		keys := user.SSHKeys()
		if len(keys) != 1 || keys[0].ID() != "key-1" || keys[0].Name() != "laptop" ||
			!keys[0].CreatedAt().Equal(now) {
			t.Fatalf("keys = %+v", keys)
		}
	})

	t.Run("rejects the same key twice", func(t *testing.T) {
		t.Parallel()

		user := newBorrower(t)
		key := newKey(t)

		err := user.AddSSHKey("key-1", "laptop", key, now)
		if err != nil {
			t.Fatal(err)
		}

		err = user.AddSSHKey("key-2", "desktop", key, now)
		if !errors.Is(err, identity.ErrDuplicateSSHKey) {
			t.Fatalf("error = %v, want ErrDuplicateSSHKey", err)
		}

		if len(user.SSHKeys()) != 1 {
			t.Error("a rejected key must not be stored")
		}
	})

	t.Run("rejects invalid names", func(t *testing.T) {
		t.Parallel()

		for _, name := range []string{"", strings.Repeat("あ", 65)} {
			user := newBorrower(t)

			err := user.AddSSHKey("key-1", name, newKey(t), now)
			if !errors.Is(err, identity.ErrInvalidSSHKeyName) {
				t.Errorf("name %q: error = %v, want ErrInvalidSSHKeyName", name, err)
			}
		}
	})
}

func TestRemoveSSHKey(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)
	user := newBorrower(t)

	err := user.AddSSHKey("key-1", "laptop", newKey(t), now)
	if err != nil {
		t.Fatal(err)
	}

	err = user.RemoveSSHKey("missing")
	if !errors.Is(err, identity.ErrSSHKeyNotFound) {
		t.Fatalf("error = %v, want ErrSSHKeyNotFound", err)
	}

	err = user.RemoveSSHKey("key-1")
	if err != nil {
		t.Fatal(err)
	}

	if len(user.SSHKeys()) != 0 {
		t.Error("key was not removed")
	}
}

func TestSSHKeysReturnsACopy(t *testing.T) {
	t.Parallel()

	user := newBorrower(t)

	err := user.AddSSHKey("key-1", "laptop", newKey(t), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	user.SSHKeys()[0] = identity.SSHKey{}

	if user.SSHKeys()[0].ID() != "key-1" {
		t.Error("modifying the returned slice changed the aggregate")
	}
}
