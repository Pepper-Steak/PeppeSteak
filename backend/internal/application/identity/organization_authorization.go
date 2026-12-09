package identity

import (
	"context"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// canCreateOrganization reads only the memberships that can qualify this user.
func canCreateOrganization(
	ctx context.Context, tx OrganizationTransaction, user *domain.User, now time.Time,
) (bool, error) {
	if user.Role() != domain.RoleBorrower || user.PersonallyInvited() {
		return domain.CanCreateOrganization(user, nil, now), nil
	}

	organizations, err := tx.ListOrganizationsForUser(ctx, user.ID())
	if err != nil {
		return false, err
	}

	return domain.CanCreateOrganization(user, organizations, now), nil
}

func memberAdminEligible(
	ctx context.Context, tx OrganizationTransaction, user *domain.User,
	member domain.OrganizationMember, now time.Time,
) (bool, error) {
	if !member.Admin() || !member.Active(now) {
		return false, nil
	}

	return canCreateOrganization(ctx, tx, user, now)
}

// eligibleOrganizationAdmins resolves current eligibility within the caller's transaction.
func eligibleOrganizationAdmins(
	ctx context.Context, tx ManagementTransaction, organization *domain.Organization, now time.Time,
) (domain.EligibleOrganizationAdmins, error) {
	eligible := make(domain.EligibleOrganizationAdmins)

	for _, member := range organization.Members() {
		if !member.Admin() || !member.Active(now) {
			continue
		}

		user, err := tx.FindUser(ctx, member.UserID())
		if err != nil {
			return nil, err
		}

		allowed, err := canCreateOrganization(ctx, tx, &user, now)
		if err != nil {
			return nil, err
		}

		eligible[member.UserID()] = allowed
	}

	return eligible, nil
}
