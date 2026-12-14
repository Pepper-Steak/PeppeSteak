package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/system"
)

// InvitationSecrets creates unpredictable IDs and invitation tokens.
type InvitationSecrets struct{}

// NewID creates an opaque user-compatible identifier.
func (InvitationSecrets) NewID() string { return "user_" + system.RandomToken() }

// NewOrganizationID creates an opaque organization identifier distinct from user IDs.
func (InvitationSecrets) NewOrganizationID() string { return "org_" + system.RandomToken() }

// NewToken generates 256 bits of randomness for a single-use invitation.
// crypto/rand.Read never fails; it stops the process when the OS cannot supply randomness.
func (InvitationSecrets) NewToken() string {
	var token [32]byte

	_, _ = rand.Read(token[:])

	return base64.RawURLEncoding.EncodeToString(token[:])
}

// Digest hashes a token before it is persisted.
func (InvitationSecrets) Digest(token string) string {
	digest := sha256.Sum256([]byte(token))

	return hex.EncodeToString(digest[:])
}
