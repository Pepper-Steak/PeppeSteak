package lending

import "errors"

// 貸出の不変条件と保存の契約に関する判定用エラー。
var (
	ErrInvalidBorrower   = errors.New("lending: specify exactly one borrower")
	ErrInvalidLending    = errors.New("lending: invalid lending")
	ErrInvalidExpiry     = errors.New("lending: invalid expiry")
	ErrInvalidResources  = errors.New("lending: invalid resources")
	ErrQuotaExceeded     = errors.New("lending: quota exceeded")
	ErrInvalidTransition = errors.New("lending: invalid transition")
	ErrExpired           = errors.New("lending: expired")
	ErrNotModifiable     = errors.New("lending: not modifiable")
	ErrExpiryNotFuture   = errors.New("lending: expiry is not in the future")
	ErrLimitsBelowUsage  = errors.New("lending: limits below usage")
	ErrNotFound          = errors.New("lending: not found")
	ErrDuplicate         = errors.New("lending: borrower already has an unfinished lending")
	ErrVersionConflict   = errors.New("lending: concurrent update")

	ErrInvalidHost            = errors.New("lending: invalid compute host")
	ErrInvalidHostResources   = errors.New("lending: invalid compute host resources")
	ErrCapacityBelowAllocated = errors.New("lending: capacity below allocated")
	ErrHostNotFound           = errors.New("lending: compute host not found")
)
