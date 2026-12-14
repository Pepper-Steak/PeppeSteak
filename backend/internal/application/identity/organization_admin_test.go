package identity_test

import (
	"errors"
	"testing"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity/identitytest"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

func TestGitHubOrganizationLifecycle(t *testing.T) {
	t.Parallel()

	fixture := newOrganizationFixture(t)
	ctx := t.Context()

	_, err := fixture.admin.AdminCreateGitHubOrganization(ctx, fixture.alice, "42")
	requireCode(t, err, "auth.owner_required")

	_, err = fixture.admin.AdminCreateGitHubOrganization(ctx, fixture.owner, "7")
	requireCode(t, err, "github_org.not_installed")

	preview, err := fixture.admin.AdminPreviewGitHubConversion(ctx, fixture.owner, fixture.orgID)
	if err != nil || preview.OrganizationAdmins != 1 || len(preview.RemovedMembers) != 0 {
		t.Fatalf("preview = %+v %v", preview, err)
	}

	_, err = fixture.members.CreateOrganizationInvitation(ctx, fixture.alice, fixture.orgID, "Eve")
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.admin.AdminConvertOrganizationToGitHub(
		ctx, fixture.owner, fixture.orgID, "42", preview.Confirmation,
	)
	requireCode(t, err, "organization.conversion_preview_changed")

	preview, err = fixture.admin.AdminPreviewGitHubConversion(ctx, fixture.owner, fixture.orgID)
	if err != nil || preview.UnusedInvitationCount != 1 {
		t.Fatalf("updated preview = %+v %v", preview, err)
	}

	converted, err := fixture.admin.AdminConvertOrganizationToGitHub(
		ctx, fixture.owner, fixture.orgID, "42", preview.Confirmation,
	)
	if err != nil || converted.Kind != "github_org" || converted.GitHubOrgID != "42" {
		t.Fatalf("convert = %+v %v", converted, err)
	}

	unused, err := fixture.store.UnusedInvitationIDs(
		ctx,
		domain.OrganizationID(fixture.orgID),
		time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC),
	)
	if err != nil || len(unused) != 0 {
		t.Fatalf("unused invitations = %v %v", unused, err)
	}

	_, err = fixture.admin.AdminCreateGitHubOrganization(ctx, fixture.owner, "42")
	requireCode(t, err, "organization.github_org_already_linked")

	installations, err := fixture.admin.AdminListGitHubInstallations(ctx, fixture.owner)
	if err != nil || len(installations) != 1 || installations[0].OrganizationID != fixture.orgID {
		t.Fatalf("installations = %+v %v", installations, err)
	}

	// 組織の管理者の役割はなくなり、招待で入った申請者は貸し手だけが外せる（D-80）。
	err = fixture.members.RemoveOrganizationMember(ctx, fixture.alice, fixture.orgID, "alice")
	requireCode(t, err, "auth.owner_required")

	err = fixture.members.RemoveOrganizationMember(ctx, fixture.owner, fixture.orgID, "alice")
	if err != nil {
		t.Fatal(err)
	}
}

func TestGitHubNotConnected(t *testing.T) {
	t.Parallel()

	store := identitytest.NewStore()
	deps := &identitytest.Dependencies{}
	service := app.NewOrganizationAdminService(store, deps, deps, nil, app.GitHubNotConnected{})

	_, err := service.AdminListGitHubInstallations(
		t.Context(),
		appactor.Principal{UserID: "owner", Role: "owner"},
	)

	problem, ok := apperror.As(err)
	if !ok || problem.Kind != apperror.KindUnavailable || !errors.Is(err, problem) {
		t.Fatalf("err = %v", err)
	}
}
