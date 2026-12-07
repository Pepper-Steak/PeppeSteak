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

func toError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return apperror.NotFound("lending.not_found")
	case errors.Is(err, ErrOperationNotFound):
		return apperror.NotFound("operation.not_found")
	case errors.Is(err, domain.ErrInvalidBorrower):
		return invalidBorrower("borrower", "specify one registered borrower")
	case errors.Is(err, domain.ErrInvalidExpiry):
		return apperror.Invalid(
			"expiresAt",
			"lending.invalid_expiry",
			"expiry must be a future RFC 3339 date",
		)
	case errors.Is(err, domain.ErrInvalidResources):
		return apperror.Invalid(
			"limits",
			"lending.invalid_limits",
			"resource limits must be positive; publicNameCount may be zero",
		)
	case errors.Is(err, domain.ErrDuplicate):
		return apperror.New(
			apperror.KindConflict,
			"lending.already_exists",
			"borrower already has an unfinished lending",
		)
	case errors.Is(err, domain.ErrExpired):
		return apperror.New(apperror.KindConflict, "lending.expired", "lending has expired")
	case errors.Is(err, domain.ErrInvalidTransition):
		return apperror.New(
			apperror.KindConflict,
			"lending.invalid_transition",
			"operation is not allowed in this state",
		)
	case errors.Is(err, domain.ErrNotModifiable):
		return apperror.New(
			apperror.KindConflict,
			"lending.not_modifiable",
			"lending is terminating or terminated",
		)
	case errors.Is(err, domain.ErrExpiryNotFuture):
		return apperror.Invalid(
			"expiresAt",
			"lending.expires_at_not_future",
			"expiry must be in the future",
		)
	case errors.Is(err, domain.ErrLimitsBelowUsage):
		return apperror.New(
			apperror.KindConflict,
			"lending.limits_below_usage",
			"limits are below the current usage",
		)
	case errors.Is(err, domain.ErrQuotaExceeded):
		return apperror.New(
			apperror.KindConflict,
			"lending.quota_exceeded",
			"usage exceeds the lending quota",
		)
	case errors.Is(err, domain.ErrVersionConflict):
		return apperror.New(
			apperror.KindConflict,
			"request.concurrent_update",
			"the data changed while saving; try again",
		)
	default:
		return err
	}
}
