package lending

import (
	"errors"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

// ErrOperationNotFound は Operation が保存されていないことを示す。保存の adapter が返す。
var ErrOperationNotFound = errors.New("lending: operation not found")

var errInvalidOperationID = errors.New("lending: ID generator returned an empty operation ID")

func invalidBorrower(field, message string) error {
	return apperror.Invalid(field, "lending.invalid_borrower", message)
}

//nolint:gochecknoglobals // immutable domain-to-API error lookup table
var lendingErrors = []apperror.Mapping{
	{
		Target:  domain.ErrNotFound,
		Kind:    apperror.KindNotFound,
		Code:    "lending.not_found",
		Field:   "",
		Message: "",
	},
	{
		Target:  ErrOperationNotFound,
		Kind:    apperror.KindNotFound,
		Code:    "operation.not_found",
		Field:   "",
		Message: "",
	},
	{
		Target:  domain.ErrInvalidBorrower,
		Kind:    apperror.KindInvalid,
		Code:    "lending.invalid_borrower",
		Field:   "borrower",
		Message: "specify one registered borrower",
	},
	{
		Target:  domain.ErrInvalidExpiry,
		Kind:    apperror.KindInvalid,
		Code:    "lending.invalid_expiry",
		Field:   "expiresAt",
		Message: "expiry must be a future RFC 3339 date",
	},
	{
		Target:  domain.ErrInvalidResources,
		Kind:    apperror.KindInvalid,
		Code:    "lending.invalid_limits",
		Field:   "limits",
		Message: "resource limits must be positive; publicNameCount may be zero",
	},
	{
		Target:  domain.ErrDuplicate,
		Kind:    apperror.KindConflict,
		Code:    "lending.already_exists",
		Field:   "",
		Message: "borrower already has an unfinished lending",
	},
	{
		Target:  domain.ErrExpired,
		Kind:    apperror.KindConflict,
		Code:    "lending.expired",
		Field:   "",
		Message: "lending has expired",
	},
	{
		Target:  domain.ErrInvalidTransition,
		Kind:    apperror.KindConflict,
		Code:    "lending.invalid_transition",
		Field:   "",
		Message: "operation is not allowed in this state",
	},
	{
		Target:  domain.ErrNotModifiable,
		Kind:    apperror.KindConflict,
		Code:    "lending.not_modifiable",
		Field:   "",
		Message: "lending is terminating or terminated",
	},
	{
		Target:  domain.ErrExpiryNotFuture,
		Kind:    apperror.KindInvalid,
		Code:    "lending.expires_at_not_future",
		Field:   "expiresAt",
		Message: "expiry must be in the future",
	},
	{
		Target:  domain.ErrLimitsBelowUsage,
		Kind:    apperror.KindConflict,
		Code:    "lending.limits_below_usage",
		Field:   "",
		Message: "limits are below the current usage",
	},
	{
		Target:  domain.ErrQuotaExceeded,
		Kind:    apperror.KindConflict,
		Code:    "lending.quota_exceeded",
		Field:   "",
		Message: "usage exceeds the lending quota",
	},
	{
		Target:  domain.ErrVersionConflict,
		Kind:    apperror.KindConflict,
		Code:    "request.concurrent_update",
		Field:   "",
		Message: "the data changed while saving; try again",
	},
}

func toError(err error) error { return apperror.Map(err, lendingErrors) }
