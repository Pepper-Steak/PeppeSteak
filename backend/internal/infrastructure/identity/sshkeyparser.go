// Package identity は SSH 公開鍵の解析、sqlc による保存、ID 生成、時計、
// 開発用ログインに関する identity コンテキストの adapter を実装する。
package identity

import (
	"encoding/base64"
	"strings"
	"unicode/utf8"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"golang.org/x/crypto/ssh"
)

// maxAuthorizedKeyCharacters は OpenAPI の maxLength と同じく Unicode 文字数で入力長を制限する。
const maxAuthorizedKeyCharacters = 2048

// SSHKeyParser は golang.org/x/crypto/ssh を使い、.pub ファイルの1行を解析する。
type SSHKeyParser struct{}

// Parse は "ssh-ed25519 <base64> [comment]" の形式だけを受け付ける。
// 宣言された種別と鍵データを照合し、ssh-ed25519 と宣言しながら
// 別の種別の鍵データを含む行は拒否する。
func (SSHKeyParser) Parse(authorizedKey string) (domain.SSHPublicKey, error) {
	text := strings.TrimSpace(authorizedKey)

	if isPrivateKeyPEM(text) {
		return domain.SSHPublicKey{}, domain.ErrPrivateKey
	}

	if utf8.RuneCountInString(authorizedKey) > maxAuthorizedKeyCharacters {
		return domain.SSHPublicKey{}, domain.ErrMalformedKey
	}

	// 1行だけを受け付け、command="..." などの authorized_keys オプションは拒否する。
	if text == "" || strings.ContainsAny(text, "\r\n") {
		return domain.SSHPublicKey{}, domain.ErrMalformedKey
	}

	fields := strings.Fields(text)
	if len(fields) < 2 { //nolint:mnd // 種別と鍵データの2フィールドが必須のため
		return domain.SSHPublicKey{}, domain.ErrMalformedKey
	}

	declared := fields[0]

	blob, err := base64.StdEncoding.DecodeString(fields[1])
	if err != nil {
		return domain.SSHPublicKey{}, domain.ErrMalformedKey
	}

	parsed, err := ssh.ParsePublicKey(blob)
	if err != nil {
		return domain.SSHPublicKey{}, domain.ErrMalformedKey
	}

	if parsed.Type() != declared {
		return domain.SSHPublicKey{}, domain.ErrMalformedKey
	}

	return domain.NewSSHPublicKey(parsed.Type(), parsed.Marshal())
}

func isPrivateKeyPEM(text string) bool {
	firstLine, _, _ := strings.Cut(text, "\n")
	firstLine = strings.TrimSuffix(firstLine, "\r")

	return strings.HasPrefix(firstLine, "-----BEGIN ") &&
		strings.HasSuffix(firstLine, "PRIVATE KEY-----")
}
