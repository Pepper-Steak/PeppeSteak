// Package outcome は操作の結果（result）を表す値を定義する。
// ログのレベルは result から決める。コンテキストに属さないので apperror と同じ位置に置く。
package outcome

import (
	"log/slog"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

// attrKey はログと監査の行で result を表すキー。書き込む場所はここだけにする。
const attrKey = "result"

// Result は操作の結果を表す。中身を隠しているので、パッケージの外から文字列で作れない。
// ゼロ値は error として扱う。値の設定忘れをログ上で見落とさないため。
type Result struct {
	name string
}

const (
	nameSuccess  = "success"
	nameRejected = "rejected"
	nameDenied   = "denied"
	nameError    = "error"
)

// Success は操作が完了した、または受け付けたことを示す。レベルは INFO。
func Success() Result {
	return Result{name: nameSuccess}
}

// Rejected は要求の内容や対象の状態が原因で断ったことを示す。レベルは WARN。
func Rejected() Result {
	return Result{name: nameRejected}
}

// Denied は認証・認可・CSRF の検査で断ったことを示す。レベルは WARN。
func Denied() Result {
	return Result{name: nameDenied}
}

// Error はサーバー側の想定外の失敗を示す。レベルは ERROR。
func Error() Result {
	return Result{name: nameError}
}

// String は result の値を返す。ゼロ値は "error"。
func (r Result) String() string {
	switch r.name {
	case nameSuccess, nameRejected, nameDenied:
		return r.name
	default:
		return nameError
	}
}

// Level は result に対応するログのレベルを返す。ゼロ値は ERROR。
func (r Result) Level() slog.Level {
	switch r.String() {
	case nameSuccess:
		return slog.LevelInfo
	case nameRejected, nameDenied:
		return slog.LevelWarn
	default:
		return slog.LevelError
	}
}

// Attr はログの属性を返す。"result" をログへ書くときは必ずこれを使う。
func (r Result) Attr() slog.Attr {
	return slog.String(attrKey, r.String()) //nolint:sloglint // result キーを書く唯一の場所
}

// FromKind は apperror.Kind から result を決める。
func FromKind(kind apperror.Kind) Result {
	switch kind {
	case apperror.KindInvalid,
		apperror.KindNotFound,
		apperror.KindConflict,
		apperror.KindGone:
		return Rejected()
	case apperror.KindUnauthenticated, apperror.KindForbidden:
		return Denied()
	case apperror.KindUnavailable, apperror.KindServiceUnavailable:
		return Error()
	}

	// 未知の Kind も想定外の失敗として扱う。
	return Error()
}

// FromError は err から result を決める。nil は成功、*apperror.Error は Kind、
// それ以外は想定外の失敗として扱う。
func FromError(err error) Result {
	if err == nil {
		return Success()
	}

	appErr, ok := apperror.As(err)
	if !ok {
		return Error()
	}

	return FromKind(appErr.Kind)
}
