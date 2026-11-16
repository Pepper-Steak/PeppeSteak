package identity

import "errors"

// identity コンテキストの判定用エラー。呼び出し元は errors.Is で比較する。
var (
	// ErrUserNotFound は指定した ID の利用者がいないことを示す。
	ErrUserNotFound = errors.New("identity: user not found")
	// ErrSSHKeyNotFound は利用者に指定した ID の公開鍵がないことを示す。
	ErrSSHKeyNotFound = errors.New("identity: ssh key not found")
	// ErrDuplicateSSHKey は利用者が同じ公開鍵を登録済みであることを示す。
	ErrDuplicateSSHKey = errors.New("identity: ssh key already registered")
	// ErrSSHKeyLimitExceeded は利用者が登録できる公開鍵の暫定上限を超えたことを示す。
	ErrSSHKeyLimitExceeded = errors.New("identity: ssh key limit exceeded")
	// ErrInvalidSSHKeyID は公開鍵 ID が空であることを示す。
	ErrInvalidSSHKeyID = errors.New("identity: invalid ssh key id")
	// ErrDuplicateSSHKeyID は利用者が同じ公開鍵 ID を登録済みであることを示す。
	ErrDuplicateSSHKeyID = errors.New("identity: ssh key id already registered")
	// ErrInvalidSSHPublicKey は公開鍵が未設定または不正であることを示す。
	ErrInvalidSSHPublicKey = errors.New("identity: invalid ssh public key")
	// ErrFingerprintTaken は他の利用者が同じ公開鍵を登録済みであることを示す。
	ErrFingerprintTaken = errors.New("identity: ssh key fingerprint already taken")
	// ErrInvalidSSHKeyName は公開鍵の名前が空か長すぎることを示す。
	ErrInvalidSSHKeyName = errors.New("identity: invalid ssh key name")
	// ErrUnsupportedKeyType は公開鍵が有効でも ssh-ed25519 以外であることを示す。
	ErrUnsupportedKeyType = errors.New("identity: unsupported ssh key type")
	// ErrMalformedKey は入力が正しい形式の OpenSSH 公開鍵ではないことを示す。
	ErrMalformedKey = errors.New("identity: malformed ssh public key")
	// ErrPrivateKey は入力が秘密鍵と見られることを示す。
	ErrPrivateKey = errors.New("identity: private key submitted")
	// ErrVersionConflict は読込後に利用者の情報が変更されたことを示す。
	ErrVersionConflict = errors.New("identity: user version conflict")
	// ErrInvalidUser は利用者の値が不変条件に違反することを示す。
	ErrInvalidUser = errors.New("identity: invalid user")
)
