package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// InvitationSecrets creates unpredictable IDs and invitation tokens.
type InvitationSecrets struct{}

// NewID creates an opaque user-compatible identifier.
func (InvitationSecrets) NewID() string { return "user_" + randomHex() }

// NewOrganizationID creates an opaque organization identifier distinct from user IDs.
func (InvitationSecrets) NewOrganizationID() string { return "org_" + randomHex() }

// NewToken generates 256 bits of randomness for a single-use invitation.
func (InvitationSecrets) NewToken() (string, error) {
	var token [32]byte

	_, err := rand.Read(token[:])
	if err != nil {
		return "", fmt.Errorf("generate invitation token: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(token[:]), nil
}

// Digest hashes a token before it is persisted.
func (InvitationSecrets) Digest(token string) string {
	digest := sha256.Sum256([]byte(token))

	return hex.EncodeToString(digest[:])
}
