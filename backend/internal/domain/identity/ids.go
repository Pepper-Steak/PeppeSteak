package identity

// UserID は User を識別する。呼び出し元は ID の中身を解釈しない。
type UserID string

// SSHKeyID は User が登録した SSH 公開鍵を識別する。
type SSHKeyID string
