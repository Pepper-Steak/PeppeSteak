// Package apperror はユースケースと presentation の間で使うエラーの契約を定義する。
// ユースケースが返す *Error を presentation が HTTP の問題応答へ変換する。
package apperror

import (
	"errors"
)

// Kind は通信方式に依存せずエラーを分類する。
type Kind int

// アプリケーションエラーの種類。
const (
	// KindInvalid は値の検証に失敗したことを示す（HTTP 422）。
	KindInvalid Kind = iota + 1
	// KindUnauthenticated は呼び出し元がログインしていないことを示す（HTTP 401）。
	KindUnauthenticated
	// KindForbidden は対象に関係なく依頼を拒否することを示す（HTTP 403）。
	KindForbidden
	// KindNotFound は対象が存在しないか、他の利用者に属することを示す（HTTP 404）。
	KindNotFound
	// KindConflict は現在の状態では操作できないことを示す（HTTP 409）。
	KindConflict
	// KindUnavailable はユースケースが未実装であることを示す（HTTP 501）。
	KindUnavailable
	// KindGone indicates an expired or consumed invitation (HTTP 410).
	KindGone
	// KindServiceUnavailable は処理に必要な設定や依存先が利用できないことを示す（HTTP 503）。
	KindServiceUnavailable
)

// Error はクライアントが対処できるエラーを表す。Code は安定した識別子として Frontend に返す。
// Cause は記録のために元のエラーを保つ。応答には出さない。
type Error struct {
	Kind    Kind
	Code    string
	Field   string
	Message string
	Cause   error
}

// Error は error インターフェースを実装する。
func (e *Error) Error() string {
	return e.Code + ": " + e.Message
}

// Unwrap は記録のために保った元のエラーを返す。
func (e *Error) Unwrap() error {
	return e.Cause
}

// New は対象フィールドを持たない Error を作る。
func New(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Field: "", Message: message, Cause: nil}
}

// Invalid はリクエストの1フィールドに対する検証エラーを作る。
func Invalid(field, code, message string) *Error {
	return &Error{Kind: KindInvalid, Code: code, Field: field, Message: message, Cause: nil}
}

// NotFound は対象が存在しない場合と他の利用者に属する場合の両方で返す。
// これにより、他の利用者の ID が存在するかどうかを呼び出し元に知らせない。
func NotFound(code string) *Error {
	return New(KindNotFound, code, "not found")
}

// Unauthenticated は有効なセッションがない場合に返す。
func Unauthenticated() *Error {
	return New(KindUnauthenticated, "auth.unauthenticated", "login required")
}

// ServiceUnavailable は依存先に問い合わせられない場合に返す（HTTP 503）。cause はログにだけ残す。
func ServiceUnavailable(code, message string, cause error) *Error {
	return &Error{
		Kind:    KindServiceUnavailable,
		Code:    code,
		Field:   "",
		Message: message,
		Cause:   cause,
	}
}

// NotImplemented はユースケースに必要な保存先などがまだ接続されていない場合に返す（HTTP 501）。
func NotImplemented(message string) *Error {
	return New(KindUnavailable, "api.not_implemented", message)
}

// codeConcurrentUpdate は保存の競合を再試行し尽くしたことを示す code。
const codeConcurrentUpdate = "request.concurrent_update"

// ConcurrentUpdate は保存の競合を再試行し尽くした場合に返す。
func ConcurrentUpdate() *Error {
	return New(KindConflict, codeConcurrentUpdate, "the data changed while saving; try again")
}

// ConcurrentUpdateMapping maps a domain conflict to the canonical concurrent-update contract.
func ConcurrentUpdateMapping(target error) Mapping {
	return Mapping{
		Target: target, Kind: KindConflict, Code: codeConcurrentUpdate,
		Field: "", Message: "the data changed while saving; try again",
	}
}

// IsConcurrentUpdate は err が ConcurrentUpdate のエラーかどうかを返す。
func IsConcurrentUpdate(err error) bool {
	problem, ok := As(err)

	return ok && problem.Code == codeConcurrentUpdate
}

// As は err が *Error ならその値を返す。
func As(err error) (*Error, bool) {
	var target *Error

	ok := errors.As(err, &target)

	return target, ok
}

// Mapping associates a domain error with its stable application error contract.
type Mapping struct {
	Target  error
	Kind    Kind
	Code    string
	Field   string
	Message string
}

// Map returns the first matching application error, or the original error when unmapped.
func Map(err error, mappings []Mapping) error {
	ok, mapped := Convert(err, mappings)
	if ok {
		return mapped
	}

	return err
}

// Convert maps err and reports whether a mapping matched.
func Convert(err error, mappings []Mapping) (bool, error) {
	for _, mapping := range mappings {
		if !errors.Is(err, mapping.Target) {
			continue
		}

		if mapping.Kind == KindNotFound {
			return true, NotFound(mapping.Code)
		}

		return true, &Error{
			Kind: mapping.Kind, Code: mapping.Code, Field: mapping.Field, Message: mapping.Message,
			Cause: nil,
		}
	}

	return false, err
}
