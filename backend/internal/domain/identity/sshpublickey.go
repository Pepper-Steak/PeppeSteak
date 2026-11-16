package identity

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
)

// AlgorithmEd25519 は受け付ける唯一の SSH 鍵アルゴリズムを表す（F-13）。
const AlgorithmEd25519 = "ssh-ed25519"

const (
	sshLengthPrefixSize    = 4
	ed25519PublicKeyLength = 32
	ed25519KeyLengthOffset = sshLengthPrefixSize + len(AlgorithmEd25519)
	ed25519KeyDataOffset   = ed25519KeyLengthOffset + sshLengthPrefixSize
	ed25519BlobLength      = ed25519KeyDataOffset + ed25519PublicKeyLength
	fingerprintPrefix      = "SHA256:"
)

// ed25519BlobPrefix は Ed25519 鍵データの先頭にあるアルゴリズム名のバイナリ表現を返す。
func ed25519BlobPrefix() []byte {
	return append([]byte{0, 0, 0, byte(len(AlgorithmEd25519))}, AlgorithmEd25519...)
}

// SSHPublicKey は Ed25519 公開鍵を表す。fingerprint は鍵データから計算するため、
// 鍵データと食い違わない。
type SSHPublicKey struct {
	blob        []byte
	fingerprint string
}

// NewSSHPublicKey は宣言されたアルゴリズムと鍵データがともに Ed25519 か検証する。
// blob は OpenSSH 公開鍵の行から復号した鍵データである。
func NewSSHPublicKey(algorithm string, blob []byte) (SSHPublicKey, error) {
	if algorithm != AlgorithmEd25519 {
		return SSHPublicKey{}, ErrUnsupportedKeyType
	}

	if len(blob) != ed25519BlobLength || !bytes.HasPrefix(blob, ed25519BlobPrefix()) ||
		binary.BigEndian.Uint32(
			blob[ed25519KeyLengthOffset:ed25519KeyDataOffset],
		) != ed25519PublicKeyLength {
		return SSHPublicKey{}, ErrMalformedKey
	}

	sum := sha256.Sum256(blob)

	return SSHPublicKey{
		blob:        bytes.Clone(blob),
		fingerprint: fingerprintPrefix + base64.RawStdEncoding.EncodeToString(sum[:]),
	}, nil
}

// Algorithm は SSH 鍵のアルゴリズム名を返す。
func (SSHPublicKey) Algorithm() string {
	return AlgorithmEd25519
}

// Blob は SSH バイナリ形式の鍵データのコピーを返す。
func (k SSHPublicKey) Blob() []byte {
	return bytes.Clone(k.blob)
}

// Fingerprint は "SHA256:..." 形式の OpenSSH 用 SHA256 fingerprint を返す。
func (k SSHPublicKey) Fingerprint() string {
	return k.fingerprint
}
