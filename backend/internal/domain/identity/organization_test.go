package identity_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

func orgNow() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }

func invitedOnly(t *testing.T) domain.GoogleAccounts {
	t.Helper()

	google, err := domain.NewGoogleAccounts(domain.GoogleAccountsInvitedOnly, "")
	if err != nil {
		t.Fatal(err)
	}

	return google
}

func appliedOrganization(t *testing.T) domain.Organization {
	t.Helper()

	org, err := domain.ApplyOrganization(
		"org-lab",
		"Lab",
		"research",
		invitedOnly(t),
		"alice",
		orgNow(),
	)
	if err != nil {
		t.Fatal(err)
	}

	return org
}

func approvedOrganization(t *testing.T) domain.Organization {
	t.Helper()

	org := appliedOrganization(t)

	err := org.Approve(invitedOnly(t), false)
	if err != nil {
		t.Fatal(err)
	}

	return org
}

func TestNewGoogleAccounts(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		mode   domain.GoogleAccountMode
		domain string
		want   string
		ok     bool
	}{
		{"invited only", domain.GoogleAccountsInvitedOnly, "", "", true},
		{"invited only with domain", domain.GoogleAccountsInvitedOnly, "example.ac.jp", "", false},
		{"workspace", domain.GoogleAccountsWorkspace, " Example.AC.jp ", "example.ac.jp", true},
		{"workspace without domain", domain.GoogleAccountsWorkspace, "", "", false},
		{"workspace without dot", domain.GoogleAccountsWorkspace, "localhost", "", false},
		{"workspace with space", domain.GoogleAccountsWorkspace, "a b.jp", "", false},
		{"workspace with double dot", domain.GoogleAccountsWorkspace, "a..jp", "", false},
		{"workspace label starts with hyphen", domain.GoogleAccountsWorkspace, "-lab.example.jp", "", false},
		{"workspace label ends with hyphen", domain.GoogleAccountsWorkspace, "lab-.example.jp", "", false},
		{"workspace label is too long", domain.GoogleAccountsWorkspace, strings.Repeat("a", 64) + ".jp", "", false},
		{
			"workspace domain is too long", domain.GoogleAccountsWorkspace,
			strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." +
				strings.Repeat("c", 63) + "." + strings.Repeat("d", 63), "", false,
		},
		{"unknown", "all", "", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			google, err := domain.NewGoogleAccounts(test.mode, test.domain)
			if (err == nil) != test.ok {
				t.Fatalf("err = %v", err)
			}

			if test.ok && google.Domain() != test.want {
				t.Fatalf("domain = %q", google.Domain())
			}
		})
	}
}

func TestApplyOrganizationValidation(t *testing.T) {
	t.Parallel()

	google := invitedOnly(t)

	for _, test := range []struct {
		name, orgName, purpose string
		applicant              domain.UserID
		want                   error
	}{
		{"empty name", "", "research", "alice", domain.ErrInvalidOrganizationName},
		{"blank name", "  ", "research", "alice", domain.ErrInvalidOrganizationName},
		{"long name", strings.Repeat("a", 65), "research", "alice", domain.ErrInvalidOrganizationName},
		{"control in name", "La\x00b", "research", "alice", domain.ErrInvalidOrganizationName},
		{"empty purpose", "Lab", "", "alice", domain.ErrInvalidOrganizationPurpose},
		{"long purpose", "Lab", strings.Repeat("a", 501), "alice", domain.ErrInvalidOrganizationPurpose},
		{"no applicant", "Lab", "research", "", domain.ErrInvalidOrganization},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := domain.ApplyOrganization(
				"org",
				test.orgName,
				test.purpose,
				google,
				test.applicant,
				orgNow(),
			)
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v", err)
			}
		})
	}

	_, err := domain.ApplyOrganization(
		"org",
		"Lab",
		"multi\nline purpose",
		google,
		"alice",
		orgNow(),
	)
	if err != nil {
		t.Fatalf("newline in purpose: %v", err)
	}
}

func TestApplyMakesApplicantFirstAdmin(t *testing.T) {
	t.Parallel()

	org := appliedOrganization(t)

	if org.Status() != domain.OrganizationStatusPending ||
		org.Kind() != domain.OrganizationKindInvitation {
		t.Fatalf("state = %s %s", org.Status(), org.Kind())
	}

	if !org.HasActiveAdminRole("alice", orgNow()) || org.ActiveMemberCount(orgNow()) != 1 {
		t.Fatal("applicant must be the first administrator")
	}

	err := org.CheckInvitationIssuance(
		orgNow(),
		domain.EligibleOrganizationAdmins{"alice": true, "bob": true},
	)
	if !errors.Is(err, domain.ErrOrganizationNotApproved) {
		t.Fatalf("pending invitation: %v", err)
	}
}

func githubOrganization(t *testing.T) domain.Organization {
	t.Helper()

	return domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:        "org-gh",
		Kind:      domain.OrganizationKindGitHubOrg,
		Name:      "pepper",
		Status:    domain.OrganizationStatusApproved,
		GitHubOrg: domain.RestoreGitHubOrg("42", "pepper"),
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember("gh-only", false, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteGitHubOrg, orgNow()),
			}),
			domain.RestoreOrganizationMember("invited", false, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteInvitation, time.Time{}),
			}),
		},
		CreatedAt: orgNow(),
		Version:   1,
	})
}

func githubOrganizationWith(t *testing.T, userID domain.UserID) domain.Organization {
	t.Helper()

	return domain.RestoreOrganization(&domain.OrganizationSnapshot{
		ID:        "org-gh",
		Kind:      domain.OrganizationKindGitHubOrg,
		Status:    domain.OrganizationStatusApproved,
		GitHubOrg: domain.RestoreGitHubOrg("42", "pepper"),
		Members: []domain.OrganizationMember{
			domain.RestoreOrganizationMember(userID, false, []domain.Membership{
				domain.RestoreMembership(domain.MembershipRouteGitHubOrg, orgNow()),
			}),
		},
		CreatedAt: orgNow(),
		Version:   1,
	})
}
