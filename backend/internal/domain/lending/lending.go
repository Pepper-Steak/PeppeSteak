// Package lending は貸出の上限、期限と状態遷移を定義する。
package lending

import "time"

// ID は貸出を識別する。
type ID string

// Status は貸出の業務上の状態である。
type Status uint8

// 貸出が取れる状態。
const (
	Active Status = iota + 1
	Paused
	Terminating
	Terminated
)

// String は状態を公開 API と保存に使う表記へ変換する。
func (s Status) String() string {
	switch s {
	case Active:
		return "active"
	case Paused:
		return "paused"
	case Terminating:
		return "terminating"
	case Terminated:
		return "terminated"
	default:
		return ""
	}
}

// Lending は貸出の集約。変更メソッドは変更後の値を返し、元の値を保持する。
type Lending struct {
	id        ID
	borrower  Borrower
	expiresAt time.Time
	limits    Resources
	status    Status
	version   int
}

// New は未来の期限を持つ有効な貸出を作る。
func New(
	id ID,
	borrower Borrower,
	expiresAt time.Time,
	limits Resources,
	now time.Time,
) (Lending, error) {
	expiresAt, err := normalizeExpiry(expiresAt)
	if err != nil {
		return Lending{}, err
	}

	if !expiresAt.After(now) {
		return Lending{}, ErrExpiryNotFuture
	}

	return Restore(id, borrower, expiresAt, limits, Active, 1)
}

// Restore は保存済みの貸出を検証して再構築する。期限切れの貸出も読み込める。
func Restore(
	id ID,
	borrower Borrower,
	expiresAt time.Time,
	limits Resources,
	status Status,
	version int,
) (Lending, error) {
	if id == "" || version < 1 {
		return Lending{}, ErrInvalidLending
	}

	_, err := NewBorrower(borrower.UserID(), borrower.OrganizationID())
	if err != nil {
		return Lending{}, err
	}

	expiresAt, err = normalizeExpiry(expiresAt)
	if err != nil {
		return Lending{}, err
	}

	err = limits.validateQuota()
	if err != nil {
		return Lending{}, err
	}

	switch status {
	case Active, Paused, Terminating, Terminated:
		return Lending{
			id:        id,
			borrower:  borrower,
			expiresAt: expiresAt,
			limits:    limits,
			status:    status,
			version:   version,
		}, nil
	default:
		return Lending{}, ErrInvalidLending
	}
}

// ID は貸出 ID を返す。
func (l Lending) ID() ID { return l.id }

// Borrower は借り手への参照を返す。
func (l Lending) Borrower() Borrower { return l.borrower }

// ExpiresAt は期限を返す。
func (l Lending) ExpiresAt() time.Time { return l.expiresAt }

// Limits は割当上限を返す。
func (l Lending) Limits() Resources { return l.limits }

// IsOpenFor は指定した借り手の未終了の貸出かを返す。一時停止中、終了処理中、期限切れも含む。
func (l Lending) IsOpenFor(borrower Borrower) bool {
	return l.borrower == borrower && l.status != Terminated
}

// Status は業務上の状態を返す。
func (l Lending) Status() Status { return l.status }

// Version は保存時の競合検査に使う版を返す。
func (l Lending) Version() int { return l.version }

// CheckAvailable は新しい作成・起動・公開を受け付けられるか確かめる。
func (l Lending) CheckAvailable(now time.Time) error {
	if l.status != Active {
		return ErrInvalidTransition
	}

	return l.checkDeadline(now)
}

// CheckUsage は予約・保留を含む使用量が全項目で上限内か検査する。
func (l Lending) CheckUsage(usage Resources) error {
	if !usage.within(l.limits) {
		return ErrQuotaExceeded
	}

	return l.limits.validateQuota()
}

// Pause は有効かつ期限内の貸出を一時停止する。期限と予約は保持する。
func (l Lending) Pause(now time.Time) (Lending, error) {
	err := l.CheckAvailable(now)
	if err != nil {
		return Lending{}, err
	}

	l.status = Paused

	return l, nil
}

// Resume は期限内の一時停止中の貸出を再開する。
func (l Lending) Resume(now time.Time) (Lending, error) {
	if l.status != Paused {
		return Lending{}, ErrInvalidTransition
	}

	err := l.checkDeadline(now)
	if err != nil {
		return Lending{}, err
	}

	l.status = Active

	return l, nil
}

// Terminate は期限切れも含め、有効・一時停止中の貸出を終了処理中にする。
func (l Lending) Terminate() (Lending, error) {
	if l.status != Active && l.status != Paused {
		return Lending{}, ErrInvalidTransition
	}

	l.status = Terminating

	return l, nil
}

// ChangeExpiry は有効・一時停止中の貸出の期限を未来の時刻へ変更する。
// 期限切れで有効のままの貸出も、期限を延ばして再び使える。
func (l Lending) ChangeExpiry(expiresAt, now time.Time) (Lending, error) {
	if !l.isModifiable() {
		return Lending{}, ErrNotModifiable
	}

	expiresAt, err := normalizeExpiry(expiresAt)
	if err != nil {
		return Lending{}, err
	}

	if !expiresAt.After(now) {
		return Lending{}, ErrExpiryNotFuture
	}

	l.expiresAt = expiresAt

	return l, nil
}

// ChangeLimits は有効・一時停止中の貸出の上限を変更する。
// 予約・保留を含む現在の使用量を下回る上限は拒否する。使用量と同じ値は許す。
func (l Lending) ChangeLimits(limits, usage Resources) (Lending, error) {
	if !l.isModifiable() {
		return Lending{}, ErrNotModifiable
	}

	err := limits.validateQuota()
	if err != nil {
		return Lending{}, err
	}

	if !usage.within(limits) {
		return Lending{}, ErrLimitsBelowUsage
	}

	l.limits = limits

	return l, nil
}

func (l Lending) isModifiable() bool {
	return l.status == Active || l.status == Paused
}

// normalizeExpiry は期限を UTC にそろえ、表現できる範囲かを確かめる。
func normalizeExpiry(expiresAt time.Time) (time.Time, error) {
	expiresAt = expiresAt.UTC()
	if expiresAt.IsZero() || expiresAt.Year() < 1 || expiresAt.Year() > 9999 {
		return time.Time{}, ErrInvalidExpiry
	}

	return expiresAt, nil
}

func (l Lending) checkDeadline(now time.Time) error {
	if !now.Before(l.expiresAt) {
		return ErrExpired
	}

	return nil
}
