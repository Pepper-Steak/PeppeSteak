package identity_test

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	infra "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity"
	"golang.org/x/crypto/ssh"
)

func authorizedKey(t *testing.T, signer any) string {
	t.Helper()

	pub, err := ssh.NewPublicKey(signer)
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub)))
}

func TestSSHKeyParser(t *testing.T) {
	t.Parallel()

	edPub, edPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	edLine := authorizedKey(t, edPub)
	edFields := strings.Fields(edLine)

	const contractKeyLimit = 2048

	japaneseCommentLine := edLine + " " + strings.Repeat("あ", 781-utf8.RuneCountInString(edLine)-1)
	if len(japaneseCommentLine) <= 2048 {
		t.Fatalf("Japanese comment test input is only %d bytes", len(japaneseCommentLine))
	}

	privateBlock, err := ssh.MarshalPrivateKey(edPriv, "")
	if err != nil {
		t.Fatal(err)
	}

	largePrivateKey := "-----BEGIN RSA PRIVATE KEY-----\n" +
		strings.Repeat("A", contractKeyLimit+500) +
		"\n-----END RSA PRIVATE KEY-----\n"

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "ed25519", input: edLine, wantErr: nil},
		{
			name:    "ed25519 with comment and spaces",
			input:   "  " + edLine + " me@laptop \n",
			wantErr: nil,
		},
		{
			name:    "comment containing private key wording",
			input:   edLine + " PRIVATE KEY backup",
			wantErr: nil,
		},
		{
			name:    "rsa",
			input:   authorizedKey(t, &rsaKey.PublicKey),
			wantErr: domain.ErrUnsupportedKeyType,
		},
		{
			name:    "ecdsa",
			input:   authorizedKey(t, &ecKey.PublicKey),
			wantErr: domain.ErrUnsupportedKeyType,
		},
		{
			name:    "private key",
			input:   string(pem.EncodeToMemory(privateBlock)),
			wantErr: domain.ErrPrivateKey,
		},
		{
			name:    "private key with CRLF line endings",
			input:   strings.ReplaceAll(string(pem.EncodeToMemory(privateBlock)), "\n", "\r\n"),
			wantErr: domain.ErrPrivateKey,
		},
		{
			name:    "large private key",
			input:   largePrivateKey,
			wantErr: domain.ErrPrivateKey,
		},
		{name: "empty", input: "", wantErr: domain.ErrMalformedKey},
		{name: "type only", input: "ssh-ed25519", wantErr: domain.ErrMalformedKey},
		{
			name:    "broken base64",
			input:   "ssh-ed25519 !!!notbase64!!!",
			wantErr: domain.ErrMalformedKey,
		},
		{
			name:    "broken key data",
			input:   "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA",
			wantErr: domain.ErrMalformedKey,
		},
		{
			name:    "declares ed25519 but carries rsa",
			input:   "ssh-ed25519 " + strings.Fields(authorizedKey(t, &rsaKey.PublicKey))[1],
			wantErr: domain.ErrMalformedKey,
		},
		{
			name:    "declares rsa but carries ed25519",
			input:   "ssh-rsa " + edFields[1],
			wantErr: domain.ErrMalformedKey,
		},
		{
			name:    "authorized_keys options",
			input:   `command="/bin/sh" ` + edLine,
			wantErr: domain.ErrMalformedKey,
		},
		{name: "two lines", input: edLine + "\n" + edLine, wantErr: domain.ErrMalformedKey},
		{
			name:    "too long",
			input:   edLine + " " + strings.Repeat("a", 3000),
			wantErr: domain.ErrMalformedKey,
		},
		{
			name: "too long with trailing whitespace",
			input: edLine + strings.Repeat(
				" ",
				contractKeyLimit+1-utf8.RuneCountInString(edLine),
			),
			wantErr: domain.ErrMalformedKey,
		},
		{
			name:    "japanese comment at character limit",
			input:   japaneseCommentLine,
			wantErr: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			key, err := infra.SSHKeyParser{}.Parse(test.input)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}

			if test.wantErr != nil {
				return
			}

			want := sshFingerprint(t, edPub)
			if key.Fingerprint() != want {
				t.Errorf(
					"fingerprint = %q, want %q (same as ssh-keygen -l)",
					key.Fingerprint(),
					want,
				)
			}
		})
	}
}

func sshFingerprint(t *testing.T, key any) string {
	t.Helper()

	pub, err := ssh.NewPublicKey(key)
	if err != nil {
		t.Fatal(err)
	}

	return ssh.FingerprintSHA256(pub)
}
