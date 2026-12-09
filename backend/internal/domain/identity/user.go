package identity

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxDisplayNameRunes = 64
	maxSSHKeyNameRunes  = 64
	maxSSHKeysPerUser   = 10
)

// Role は貸し手と借り手を区別する。
type Role string

// User が持てる役割。
const (
	RoleOwner    Role = "owner"
	RoleBorrower Role = "borrower"
)

// SSHKey は User が登録した公開鍵を表す。
type SSHKey struct {
	id        SSHKeyID
	name      string
	key       SSHPublicKey
	createdAt time.Time
}

// ID は公開鍵の ID を返す。
func (k SSHKey) ID() SSHKeyID { return k.id }

// Name は利用者が付けた名前を返す。
func (k SSHKey) Name() string { return k.name }

// PublicKey は公開鍵を返す。
func (k SSHKey) PublicKey() SSHPublicKey { return k.key }

// CreatedAt は公開鍵の登録日時を返す。
func (k SSHKey) CreatedAt() time.Time { return k.createdAt }

// RestoreSSHKey は保存済みの公開鍵を再構築する。Repository だけが呼ぶ。
func RestoreSSHKey(id SSHKeyID, name string, key SSHPublicKey, createdAt time.Time) SSHKey {
	return SSHKey{id: id, name: name, key: key, createdAt: createdAt}
}

// User はログインできる利用者と登録済みの SSH 公開鍵をまとめた集約である。
// 利用者間での fingerprint の一意性は Repository が守る。
//
//nolint:recvcheck // 読取は値レシーバーを使い、状態変更はポインター経由で集約を更新するため
type User struct {
	id             UserID
	displayName    string
	role           Role
	keys           []SSHKey
	identities     []ExternalIdentity
	version        int
	personalInvite bool
}

// NewUser は初期 version 1 の利用者を作る。
func NewUser(id UserID, displayName string, role Role) (User, error) {
	if id == "" || strings.TrimSpace(displayName) == "" ||
		utf8.RuneCountInString(displayName) > maxDisplayNameRunes ||
		strings.IndexFunc(displayName, unicode.IsControl) >= 0 ||
		(role != RoleOwner && role != RoleBorrower) {
		return User{}, ErrInvalidUser
	}

	return User{
		id:             id,
		displayName:    displayName,
		role:           role,
		keys:           nil,
		identities:     nil,
		version:        1,
		personalInvite: false,
	}, nil
}

// RestoreUser は保存済みの利用者を再構築する。Repository だけが呼ぶ。
func RestoreUser(id UserID, displayName string, role Role, keys []SSHKey, version int) User {
	return User{
		id:             id,
		displayName:    displayName,
		role:           role,
		keys:           slices.Clone(keys),
		identities:     nil,
		version:        version,
		personalInvite: false,
	}
}

// WithPersonalInvitation は個人として招待された利用者の状態を返す。
func (u User) WithPersonalInvitation() User {
	u.personalInvite = true

	return u
}

// PersonallyInvited は個人として招待された記録があるかを返す。
func (u User) PersonallyInvited() bool { return u.personalInvite }

// ID は利用者の ID を返す。
func (u User) ID() UserID { return u.id }

// DisplayName は UI に表示する名前を返す。
func (u User) DisplayName() string { return u.displayName }

// Role は利用者の役割を返す。
func (u User) Role() Role { return u.role }

// Version は楽観ロックに使う保存済みのバージョンを返す。
func (u User) Version() int { return u.version }

// SSHKeys は登録済みの公開鍵のコピーを返す。
func (u User) SSHKeys() []SSHKey { return slices.Clone(u.keys) }

// AddSSHKey は公開鍵を登録する。同じ利用者に同じ鍵を重複登録できない。
func (u *User) AddSSHKey(id SSHKeyID, name string, key SSHPublicKey, now time.Time) error {
	if id == "" {
		return ErrInvalidSSHKeyID
	}

	if key.Fingerprint() == "" {
		return ErrInvalidSSHPublicKey
	}

	if n := utf8.RuneCountInString(name); n == 0 || n > maxSSHKeyNameRunes ||
		strings.TrimSpace(name) == "" || strings.IndexFunc(name, isSSHKeyNameControl) >= 0 {
		return ErrInvalidSSHKeyName
	}

	for _, existing := range u.keys {
		if existing.ID() == id {
			return ErrDuplicateSSHKeyID
		}

		if existing.key.Fingerprint() == key.Fingerprint() {
			return ErrDuplicateSSHKey
		}
	}

	if len(u.keys) >= maxSSHKeysPerUser {
		return ErrSSHKeyLimitExceeded
	}

	// Clip で容量を切り詰め、値でコピーした User と同じ配列を共有しないようにする。
	u.keys = append(slices.Clip(u.keys), SSHKey{id: id, name: name, key: key, createdAt: now})

	return nil
}

func isSSHKeyNameControl(character rune) bool {
	return unicode.IsControl(character) || unicode.Is(unicode.Cf, character)
}

// RemoveSSHKey は利用者の公開鍵を削除し、監査用に削除した鍵を返す。
func (u *User) RemoveSSHKey(id SSHKeyID) (SSHKey, error) {
	index := slices.IndexFunc(u.keys, func(k SSHKey) bool { return k.id == id })
	if index < 0 {
		return SSHKey{}, ErrSSHKeyNotFound
	}

	removed := u.keys[index]
	u.keys = slices.Delete(slices.Clone(u.keys), index, index+1)

	return removed, nil
}
