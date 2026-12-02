// Package publication provides use cases for publication resources.
package publication

import (
	"context"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

// PublicNameReader reads the names associated with the selected borrower.
// An existing borrower without names is represented by an empty result.
type PublicNameReader interface {
	ListPublicNames(
		ctx context.Context,
		borrower identity.BorrowerReference,
	) ([]domain.PublicName, error)
}

// BorrowerAccess is the subset of the identity contract required by publication.
type BorrowerAccess interface {
	ActingBorrower(
		ctx context.Context,
		userID, borrowerID string,
		now time.Time,
	) (identity.BorrowerReference, error)
}

// PublicNameView contains the fields exposed in a borrower's list.
type PublicNameView struct {
	Name   string
	Status string
}

// PublicNameQueries authorizes and reads a borrower's public names.
type PublicNameQueries struct {
	reader PublicNameReader
	access BorrowerAccess
	now    func() time.Time
}

// NewPublicNameQueries wires the reader and the identity access policy.
func NewPublicNameQueries(
	reader PublicNameReader,
	access BorrowerAccess,
	now func() time.Time,
) *PublicNameQueries {
	return &PublicNameQueries{reader: reader, access: access, now: now}
}

// List returns only names in use or held for a borrower the caller can act as.
func (q *PublicNameQueries) List(ctx context.Context, borrowerID string) ([]PublicNameView, error) {
	caller, err := identity.PrincipalFromContext(ctx)
	if err != nil {
		return nil, err
	}

	borrower, err := q.access.ActingBorrower(ctx, caller.UserID, borrowerID, q.now())
	if err != nil {
		return nil, err
	}

	if q.reader == nil {
		return nil, apperror.New(
			apperror.KindUnavailable,
			"api.not_implemented",
			"public name inventory is unavailable",
		)
	}

	names, err := q.reader.ListPublicNames(ctx, borrower)
	if err != nil {
		return nil, err
	}

	items := make([]PublicNameView, 0, len(names))
	for _, name := range names {
		if name.ListedForBorrower() {
			items = append(items, PublicNameView{Name: name.Name(), Status: string(name.Status())})
		}
	}

	return items, nil
}
