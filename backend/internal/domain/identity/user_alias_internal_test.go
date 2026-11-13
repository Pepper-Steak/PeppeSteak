package identity

import (
	"testing"
	"time"
)

func TestAddSSHKeyDoesNotMutateValueCopies(t *testing.T) {
	t.Parallel()

	original := User{keys: make([]SSHKey, 1, 4)}
	original.keys[0] = SSHKey{id: "existing", key: aliasTestKey(t, 1)}

	first, second := original, original
	now := time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)
	if err := first.AddSSHKey("first", "first", aliasTestKey(t, 2), now); err != nil {
		t.Fatal(err)
	}
	if err := second.AddSSHKey("second", "second", aliasTestKey(t, 3), now); err != nil {
		t.Fatal(err)
	}

	assertSSHKeyIDs(t, original.keys, "existing")
	assertSSHKeyIDs(t, first.keys, "existing", "first")
	assertSSHKeyIDs(t, second.keys, "existing", "second")
}

func aliasTestKey(t *testing.T, value byte) SSHPublicKey {
	t.Helper()

	blob := append(ed25519BlobPrefix(), 0, 0, 0, 32)
	for range 32 {
		blob = append(blob, value)
	}

	key, err := NewSSHPublicKey(AlgorithmEd25519, blob)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

func assertSSHKeyIDs(t *testing.T, keys []SSHKey, want ...SSHKeyID) {
	t.Helper()

	if len(keys) != len(want) {
		t.Fatalf("keys = %+v, want IDs %v", keys, want)
	}
	for index, key := range keys {
		if key.ID() != want[index] {
			t.Fatalf("key %d ID = %q, want %q", index, key.ID(), want[index])
		}
	}
}
