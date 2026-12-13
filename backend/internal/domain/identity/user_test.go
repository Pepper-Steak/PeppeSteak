package identity_test

import (
	"errors"
	"fmt"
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

func TestNewUserStartsAtVersionOne(t *testing.T) {
	t.Parallel()

	user := newBorrower(t)
	if user.Version() != 1 {
		t.Fatalf("version = %d, want 1", user.Version())
	}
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

		for _, testCase := range []struct {
			name  string
			value string
		}{
			{"empty", ""},
			{"whitespace", " \t\n "},
			{"too long", strings.Repeat("あ", 65)},
			{"newline", "key\ncomment"},
			{"nul", "key\x00comment"},
			{"right to left override", "key\u202ecomment"},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				t.Parallel()

				user := newBorrower(t)

				err := user.AddSSHKey("key-1", testCase.value, newKey(t), now)
				if !errors.Is(err, identity.ErrInvalidSSHKeyName) {
					t.Errorf("name %q: error = %v, want ErrInvalidSSHKeyName", testCase.value, err)
				}
			})
		}
	})
}

func TestAddSSHKeyRejectsInvalidState(t *testing.T) {
	t.Parallel()

	const temporaryKeyLimit = 10

	now := time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)
	validKey := newKey(t)
	tests := []struct {
		name          string
		keyID         identity.SSHKeyID
		keyName       string
		publicKey     identity.SSHPublicKey
		seedDuplicate bool
		seedToLimit   bool
		wantErr       error
		wantCount     int
	}{
		{
			name:      "rejects an empty key ID",
			keyName:   "laptop",
			publicKey: validKey,
			wantErr:   identity.ErrInvalidSSHKeyID,
		},
		{
			name:    "rejects an empty public key",
			keyID:   "key-1",
			keyName: "laptop",
			wantErr: identity.ErrInvalidSSHPublicKey,
		},
		{
			name:          "rejects a duplicate key ID",
			keyID:         "key-1",
			keyName:       "desktop",
			publicKey:     validKey,
			seedDuplicate: true,
			wantErr:       identity.ErrDuplicateSSHKeyID,
			wantCount:     1,
		},
		{
			name:        "rejects keys beyond the temporary per-user limit",
			keyID:       "one-too-many",
			keyName:     "laptop",
			publicKey:   validKey,
			seedToLimit: true,
			wantErr:     identity.ErrSSHKeyLimitExceeded,
			wantCount:   temporaryKeyLimit,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			user := newBorrower(t)
			if testCase.seedDuplicate {
				err := user.AddSSHKey(testCase.keyID, "laptop", newKey(t), now)
				if err != nil {
					t.Fatal(err)
				}
			}

			if testCase.seedToLimit {
				for index := range temporaryKeyLimit {
					err := user.AddSSHKey(
						identity.SSHKeyID(fmt.Sprintf("key-%d", index)),
						"laptop",
						newKey(t),
						now,
					)
					if err != nil {
						t.Fatalf("add key %d: %v", index, err)
					}
				}
			}

			err := user.AddSSHKey(testCase.keyID, testCase.keyName, testCase.publicKey, now)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("error = %v, want %v", err, testCase.wantErr)
			}

			if len(user.SSHKeys()) != testCase.wantCount {
				t.Fatalf("key count = %d, want %d", len(user.SSHKeys()), testCase.wantCount)
			}
		})
	}
}

func TestRemoveSSHKey(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)
	user := newBorrower(t)

	err := user.AddSSHKey("key-1", "laptop", newKey(t), now)
	if err != nil {
		t.Fatal(err)
	}

	_, err = user.RemoveSSHKey("missing")
	if !errors.Is(err, identity.ErrSSHKeyNotFound) {
		t.Fatalf("error = %v, want ErrSSHKeyNotFound", err)
	}

	removedKey, err := user.RemoveSSHKey("key-1")
	if err != nil {
		t.Fatal(err)
	}

	if removedKey.ID() != "key-1" || removedKey.Name() != "laptop" {
		t.Fatalf("unexpected removed key: %v", removedKey.ID())
	}

	if len(user.SSHKeys()) != 0 {
		t.Error("key was not removed")
	}
}

func TestRemoveSSHKeyDoesNotMutateValueCopy(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)

	original := newBorrower(t)

	err := original.AddSSHKey("key-a", "laptop", newKey(t), now)
	if err != nil {
		t.Fatal(err)
	}

	err = original.AddSSHKey("key-b", "desktop", newKey(t), now)
	if err != nil {
		t.Fatal(err)
	}

	clone := original

	_, err = clone.RemoveSSHKey("key-a")
	if err != nil {
		t.Fatal(err)
	}

	keys := original.SSHKeys()
	if len(keys) != 2 || keys[0].ID() != "key-a" || keys[1].ID() != "key-b" {
		t.Fatalf("original keys after removing from its clone = %+v", keys)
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
