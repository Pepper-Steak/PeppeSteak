package identity_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// ed25519Blob は新しい Ed25519 公開鍵の SSH バイナリ形式を作る。
func ed25519Blob(t *testing.T) []byte {
	t.Helper()

	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	blob := []byte{0, 0, 0, byte(len(identity.AlgorithmEd25519))}
	blob = append(blob, identity.AlgorithmEd25519...)
	blob = append(blob, 0, 0, 0, ed25519.PublicKeySize)

	return append(blob, pub...)
}

func TestNewSSHPublicKey(t *testing.T) {
	t.Parallel()

	valid := ed25519Blob(t)
	invalidKeyLength := append([]byte(nil), valid...)
	keyLengthOffset := 4 + len(identity.AlgorithmEd25519)
	binary.BigEndian.PutUint32(invalidKeyLength[keyLengthOffset:keyLengthOffset+4], 0)

	tests := []struct {
		name      string
		algorithm string
		blob      []byte
		wantErr   error
	}{
		{name: "ed25519", algorithm: identity.AlgorithmEd25519, blob: valid, wantErr: nil},
		{
			name:      "rsa is unsupported",
			algorithm: "ssh-rsa",
			blob:      valid,
			wantErr:   identity.ErrUnsupportedKeyType,
		},
		{
			name:      "ecdsa is unsupported",
			algorithm: "ecdsa-sha2-nistp256",
			blob:      valid,
			wantErr:   identity.ErrUnsupportedKeyType,
		},
		{
			name:      "empty algorithm",
			algorithm: "",
			blob:      valid,
			wantErr:   identity.ErrUnsupportedKeyType,
		},
		{
			name:      "declared ed25519 but empty data",
			algorithm: identity.AlgorithmEd25519,
			blob:      nil,
			wantErr:   identity.ErrMalformedKey,
		},
		{
			name:      "declared ed25519 but truncated",
			algorithm: identity.AlgorithmEd25519,
			blob:      valid[:20],
			wantErr:   identity.ErrMalformedKey,
		},
		{
			name:      "declared key data length is invalid",
			algorithm: identity.AlgorithmEd25519,
			blob:      invalidKeyLength,
			wantErr:   identity.ErrMalformedKey,
		},
		{
			name:      "declared ed25519 but data is another type",
			algorithm: identity.AlgorithmEd25519,
			blob:      append([]byte{0, 0, 0, 7}, []byte(strings.Repeat("x", 44))...),
			wantErr:   identity.ErrMalformedKey,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			key, err := identity.NewSSHPublicKey(test.algorithm, test.blob)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}

			if test.wantErr == nil && !strings.HasPrefix(key.Fingerprint(), "SHA256:") {
				t.Errorf("fingerprint = %q, want SHA256: prefix", key.Fingerprint())
			}
		})
	}
}

func TestSSHPublicKeyFingerprintIsDerivedFromKeyData(t *testing.T) {
	t.Parallel()

	blob := ed25519Blob(t)

	first, err := identity.NewSSHPublicKey(identity.AlgorithmEd25519, blob)
	if err != nil {
		t.Fatal(err)
	}

	again, err := identity.NewSSHPublicKey(identity.AlgorithmEd25519, blob)
	if err != nil {
		t.Fatal(err)
	}

	other, err := identity.NewSSHPublicKey(identity.AlgorithmEd25519, ed25519Blob(t))
	if err != nil {
		t.Fatal(err)
	}

	if first.Fingerprint() != again.Fingerprint() {
		t.Error("same key data must give the same fingerprint")
	}

	if first.Fingerprint() == other.Fingerprint() {
		t.Error("different key data must give different fingerprints")
	}
}

func TestSSHPublicKeyDoesNotAliasInput(t *testing.T) {
	t.Parallel()

	blob := ed25519Blob(t)

	key, err := identity.NewSSHPublicKey(identity.AlgorithmEd25519, blob)
	if err != nil {
		t.Fatal(err)
	}

	want := key.Fingerprint()
	blob[len(blob)-1] ^= 0xff
	key.Blob()[0] = 0xff

	again, err := identity.NewSSHPublicKey(identity.AlgorithmEd25519, key.Blob())
	if err != nil {
		t.Fatalf("stored blob was modified through an alias: %v", err)
	}

	if again.Fingerprint() != want {
		t.Error("fingerprint changed after the input was modified")
	}
}
