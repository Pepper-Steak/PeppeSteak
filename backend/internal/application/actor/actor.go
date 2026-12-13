// Package actor defines the authenticated caller and borrower references shared by contexts.
package actor

import (
	"context"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
)

// Principal identifies the authenticated caller.
type Principal struct {
	UserID string
	Role   string
}

type principalKey struct{}

// WithPrincipal stores the authenticated caller in a context at the presentation boundary.
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// PrincipalFromContext returns the authenticated caller or an unauthenticated error.
func PrincipalFromContext(ctx context.Context) (Principal, error) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	if !ok || principal.UserID == "" {
		return Principal{}, apperror.Unauthenticated()
	}

	return principal, nil
}

const (
	// BorrowerKindUser identifies an individual borrower.
	BorrowerKindUser = "user"
	// BorrowerKindOrganization identifies an organization borrower.
	BorrowerKindOrganization = "organization"
)

// BorrowerReference points to either a user or an organization.
type BorrowerReference struct {
	UserID         string
	OrganizationID string
}

// ID は参照している借り手の ID を返す。個人なら利用者 ID、組織なら組織 ID。
func (b BorrowerReference) ID() string {
	if b.OrganizationID != "" {
		return b.OrganizationID
	}

	return b.UserID
}

// Kind は借り手の種別（BorrowerKindUser か BorrowerKindOrganization）を返す。
func (b BorrowerReference) Kind() string {
	if b.OrganizationID != "" {
		return BorrowerKindOrganization
	}

	return BorrowerKindUser
}

// Is は参照が borrowerID の借り手だけを指しているかを返す。
func (b BorrowerReference) Is(borrowerID string) bool {
	return borrowerID != "" && b.valid() && b.ID() == borrowerID
}

// valid は個人と組織のどちらか一方だけを指しているかを返す。
func (b BorrowerReference) valid() bool {
	return (b.UserID == "") != (b.OrganizationID == "")
}
