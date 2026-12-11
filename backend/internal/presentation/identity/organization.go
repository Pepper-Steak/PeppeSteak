package identity

import (
	"context"
	"time"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/openapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/payload"
)

// ListOrganizations converts the HTTP contract to its application use case.
func (h *Handler) ListOrganizations(
	ctx context.Context,
	_ openapi.ListOrganizationsRequestObject,
) (openapi.ListOrganizationsResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.Organizations)
	if err != nil {
		return nil, err
	}

	views, err := h.management.Organizations.ListOrganizations(ctx, caller)
	if err != nil {
		return nil, err
	}

	return openapi.ListOrganizations200JSONResponse{Items: toOrganizations(views)}, nil
}

// ApplyOrganization converts the HTTP contract to its application use case.
func (h *Handler) ApplyOrganization(
	ctx context.Context,
	request openapi.ApplyOrganizationRequestObject,
) (openapi.ApplyOrganizationResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.Organizations)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	view, err := h.management.Organizations.ApplyOrganization(
		ctx,
		caller,
		app.ApplyOrganizationInput{
			Name:           request.Body.Name,
			Purpose:        request.Body.Purpose,
			GoogleAccounts: fromGoogleAccounts(request.Body.GoogleAccounts),
		},
	)
	if err != nil {
		return nil, err
	}

	return openapi.ApplyOrganization201JSONResponse(toOrganization(&view)), nil
}

// GetOrganization converts the HTTP contract to its application use case.
func (h *Handler) GetOrganization(
	ctx context.Context,
	request openapi.GetOrganizationRequestObject,
) (openapi.GetOrganizationResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.Organizations)
	if err != nil {
		return nil, err
	}

	view, err := h.management.Organizations.GetOrganization(ctx, caller, request.OrganizationId)
	if err != nil {
		return nil, err
	}

	return openapi.GetOrganization200JSONResponse(toOrganization(&view)), nil
}

// WithdrawOrganizationApplication converts the HTTP contract to its application use case.
func (h *Handler) WithdrawOrganizationApplication(
	ctx context.Context,
	request openapi.WithdrawOrganizationApplicationRequestObject,
) (openapi.WithdrawOrganizationApplicationResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.Organizations)
	if err != nil {
		return nil, err
	}

	err = h.management.Organizations.WithdrawOrganizationApplication(
		ctx,
		caller,
		request.OrganizationId,
	)
	if err != nil {
		return nil, err
	}

	return openapi.WithdrawOrganizationApplication204Response{}, nil
}

// ListOrganizationMembers converts the HTTP contract to its application use case.
func (h *Handler) ListOrganizationMembers(
	ctx context.Context,
	request openapi.ListOrganizationMembersRequestObject,
) (openapi.ListOrganizationMembersResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.Members)
	if err != nil {
		return nil, err
	}

	views, err := h.management.Members.ListOrganizationMembers(ctx, caller, request.OrganizationId)
	if err != nil {
		return nil, err
	}

	return openapi.ListOrganizationMembers200JSONResponse{Items: toMembers(views)}, nil
}

// AddOrganizationMember converts the HTTP contract to its application use case.
func (h *Handler) AddOrganizationMember(
	ctx context.Context,
	request openapi.AddOrganizationMemberRequestObject,
) (openapi.AddOrganizationMemberResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.Members)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	view, err := h.management.Members.AddOrganizationMember(
		ctx,
		caller,
		request.OrganizationId,
		request.Body.GithubUserId,
	)
	if err != nil {
		return nil, err
	}

	return openapi.AddOrganizationMember201JSONResponse(toMember(view)), nil
}

// UpdateOrganizationMember converts the HTTP contract to its application use case.
func (h *Handler) UpdateOrganizationMember(
	ctx context.Context,
	request openapi.UpdateOrganizationMemberRequestObject,
) (openapi.UpdateOrganizationMemberResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.Members)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	view, err := h.management.Members.UpdateOrganizationMember(
		ctx,
		caller,
		request.OrganizationId,
		request.UserId,
		app.UpdateOrganizationMemberInput{OrganizationAdmin: request.Body.OrganizationAdmin},
	)
	if err != nil {
		return nil, err
	}

	return openapi.UpdateOrganizationMember200JSONResponse(toMember(view)), nil
}

// RemoveOrganizationMember converts the HTTP contract to its application use case.
func (h *Handler) RemoveOrganizationMember(
	ctx context.Context,
	request openapi.RemoveOrganizationMemberRequestObject,
) (openapi.RemoveOrganizationMemberResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.Members)
	if err != nil {
		return nil, err
	}

	err = h.management.Members.RemoveOrganizationMember(
		ctx,
		caller,
		request.OrganizationId,
		request.UserId,
	)
	if err != nil {
		return nil, err
	}

	return openapi.RemoveOrganizationMember204Response{}, nil
}

// CreateOrganizationInvitation converts the HTTP contract to its application use case.
func (h *Handler) CreateOrganizationInvitation(
	ctx context.Context,
	request openapi.CreateOrganizationInvitationRequestObject,
) (openapi.CreateOrganizationInvitationResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.Members)
	if err != nil {
		return nil, err
	}

	if request.Body == nil {
		return nil, payload.BodyRequired()
	}

	view, err := h.management.Members.CreateOrganizationInvitation(
		ctx,
		caller,
		request.OrganizationId,
		request.Body.DisplayName,
	)
	if err != nil {
		return nil, err
	}

	return openapi.CreateOrganizationInvitation201JSONResponse{
		UserId:      view.UserID,
		DisplayName: view.DisplayName,
		Invitation:  toInvitation(view.Invitation),
	}, nil
}

// LookupGitHubUser converts the HTTP contract to its application use case.
func (h *Handler) LookupGitHubUser(
	ctx context.Context,
	request openapi.LookupGitHubUserRequestObject,
) (openapi.LookupGitHubUserResponseObject, error) {
	caller, err := managementCaller(ctx, h.management.Members)
	if err != nil {
		return nil, err
	}

	account, err := h.management.Members.LookupGitHubUser(
		ctx,
		caller,
		request.OrganizationId,
		request.Username,
	)
	if err != nil {
		return nil, err
	}

	return openapi.LookupGitHubUser200JSONResponse{
		Id:        account.ID,
		Login:     account.Login,
		Name:      payload.OptionalString(account.Name),
		AvatarUrl: account.AvatarURL,
	}, nil
}

func fromGoogleAccounts(policy openapi.GoogleAccountPolicy) app.GoogleAccountsInput {
	domain := ""
	if policy.Domain != nil {
		domain = *policy.Domain
	}

	return app.GoogleAccountsInput{Mode: string(policy.Mode), Domain: domain}
}

func toOrganizations(views []app.OrganizationView) []openapi.Organization {
	items := make([]openapi.Organization, 0, len(views))
	for index := range views {
		items = append(items, toOrganization(&views[index]))
	}

	return items
}

func toOrganization(view *app.OrganizationView) openapi.Organization {
	organization := openapi.Organization{
		Id:                                     view.ID,
		Kind:                                   openapi.OrganizationKind(view.Kind),
		Name:                                   view.Name,
		Purpose:                                nil,
		Status:                                 openapi.OrganizationStatus(view.Status),
		ApplicantId:                            nil,
		GoogleAccounts:                         nil,
		WorkspaceMembersCanCreateOrganizations: nil,
		GithubOrg:                              nil,
		MemberCount:                            view.MemberCount,
		CreatedAt:                              view.CreatedAt,
	}

	if view.Kind == string(openapi.OrganizationKindInvitation) {
		organization.Purpose = &view.Purpose
		organization.ApplicantId = &view.ApplicantID
		organization.GoogleAccounts = &openapi.GoogleAccountPolicy{
			Mode:   openapi.GoogleAccountPolicyMode(view.GoogleAccountsMode),
			Domain: payload.OptionalString(view.GoogleAccountsDomain),
		}
		organization.WorkspaceMembersCanCreateOrganizations = &view.WorkspaceMembersCanCreate
	}

	if view.GitHubOrgID != "" {
		organization.GithubOrg = &openapi.GitHubOrgRef{
			Id:   view.GitHubOrgID,
			Name: view.GitHubOrgName,
		}
	}

	return organization
}

func toMembers(views []app.OrganizationMemberView) []openapi.OrganizationMember {
	items := make([]openapi.OrganizationMember, 0, len(views))
	for _, view := range views {
		items = append(items, toMember(view))
	}

	return items
}

func toMember(view app.OrganizationMemberView) openapi.OrganizationMember {
	memberships := make([]openapi.OrganizationMembership, 0, len(view.Memberships))

	for _, membership := range view.Memberships {
		var verifiedAt *time.Time

		if !membership.VerifiedAt.IsZero() {
			value := membership.VerifiedAt
			verifiedAt = &value
		}

		memberships = append(memberships, openapi.OrganizationMembership{
			Route:      openapi.MembershipRoute(membership.Route),
			Active:     membership.Active,
			VerifiedAt: verifiedAt,
		})
	}

	return openapi.OrganizationMember{
		UserId:                    view.UserID,
		DisplayName:               view.DisplayName,
		OrganizationAdmin:         view.OrganizationAdmin,
		OrganizationAdminAssigned: view.OrganizationAdminAssigned,
		Active:                    view.Active,
		Memberships:               memberships,
	}
}
