package lending

import (
	"errors"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

var errInvalidOperationID = errors.New("lending: ID generator returned an empty operation ID")

func toError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return apperror.NotFound("lending.not_found")
	case errors.Is(err, domain.ErrInvalidBorrower):
		return apperror.Invalid(
			"borrowerId",
			"lending.invalid_borrower",
			"specify one registered borrower",
		)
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
