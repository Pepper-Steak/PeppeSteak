// Package publication provides use cases for publication resources.
package publication

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

// PublicNameReader reads the names associated with the selected borrower.
// An existing borrower without names is represented by an empty result.
type PublicNameReader interface {
	ListPublicNames(
		ctx context.Context,
		borrower appactor.BorrowerReference,
	) ([]domain.PublicName, error)
}

// BorrowerAccess is the subset of the identity contract required by publication.
type BorrowerAccess interface {
	ActingBorrower(
		ctx context.Context,
		userID, borrowerID string,
		now time.Time,
	) (appactor.BorrowerReference, error)
}

// PublicNameView contains the fields exposed in a borrower's list.
type PublicNameView struct {
	Name   string
	Status string
}

// Queries authorizes and reads a borrower's publication resources.
type Queries struct {
	publicNames PublicNameReader
	endpoints   EndpointReader
	access      BorrowerAccess
	clock       clock.Clock
}

// NewQueries wires the readers and the shared identity access policy.
func NewQueries(
	publicNames PublicNameReader,
	endpoints EndpointReader,
	access BorrowerAccess,
	current clock.Clock,
) *Queries {
	return &Queries{publicNames: publicNames, endpoints: endpoints, access: access, clock: current}
}

// ListPublicNames returns only names in use or held for an authorized borrower.
func (q *Queries) ListPublicNames(
	ctx context.Context,
	borrowerID string,
) ([]PublicNameView, error) {
	borrower, err := q.authorizeBorrower(ctx, borrowerID)
	if err != nil {
		return nil, err
	}

	if q.publicNames == nil {
		return nil, apperror.NotImplemented("public name inventory is unavailable")
	}

	names, err := q.publicNames.ListPublicNames(ctx, borrower)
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

func (q *Queries) authorizeBorrower(
	ctx context.Context,
	borrowerID string,
) (appactor.BorrowerReference, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return appactor.BorrowerReference{}, err
	}

	if borrowerID == "" {
		return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
	}

	borrower, err := q.access.ActingBorrower(ctx, caller.UserID, borrowerID, q.clock.Now())

	problem, ok := apperror.As(err)
	if ok && problem.Kind == apperror.KindNotFound {
		return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
	}

	if err != nil {
		return appactor.BorrowerReference{}, err
	}

	if (borrower.UserID != borrowerID || borrower.OrganizationID != "") &&
		(borrower.OrganizationID != borrowerID || borrower.UserID != "") {
		return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
	}

	return borrower, nil
}
