package identity

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxOrganizationNameRunes    = 64
	maxOrganizationPurposeRunes = 500
	maxWorkspaceDomainBytes     = 253
	minWorkspaceDomainLabels    = 2
	// githubOrgMembershipLifetime は同期で確かめた GitHub の Org の所属が有効な期間（D-80）。
	githubOrgMembershipLifetime = 24 * time.Hour
	// workspaceMembershipLifetime は最後のログインから Workspace の所属が有効な期間（D-78）。
	workspaceMembershipLifetime = 7 * 24 * time.Hour
)

// 組織の不変条件と状態遷移のエラー。application が安定した code に変換する。
var (
	ErrOrganizationNotFound        = errors.New("identity: organization not found")
	ErrInvalidOrganization         = errors.New("identity: invalid organization")
	ErrInvalidOrganizationName     = errors.New("identity: invalid organization name")
	ErrInvalidOrganizationPurpose  = errors.New("identity: invalid organization purpose")
	ErrInvalidGoogleAccounts       = errors.New("identity: invalid google account policy")
	ErrInvalidGitHubOrg            = errors.New("identity: invalid github org")
	ErrOrganizationAlreadyApproved = errors.New("identity: organization already approved")
	ErrOrganizationNotApproved     = errors.New("identity: organization not approved")
	ErrOrganizationAdminMissing    = errors.New("identity: organization has no administrator")
	ErrInvitationNotSupported      = errors.New(
		"identity: organization does not accept invitations",
	)
	ErrAdminNotSupported           = errors.New("identity: organization has no administrators")
	ErrWorkspaceNotSupported       = errors.New("identity: organization has no workspace policy")
	ErrAlreadyGitHubOrganization   = errors.New("identity: organization already linked to github")
	ErrOrganizationMemberNotFound  = errors.New("identity: organization member not found")
	ErrOrganizationMemberExists    = errors.New("identity: organization member already exists")
	ErrLastOrganizationAdmin       = errors.New("identity: last organization administrator")
	ErrMemberNotEligible           = errors.New("identity: member cannot become administrator")
	ErrMemberManagedByGitHub       = errors.New("identity: member is managed by github")
	ErrMemberRemovalRequiresLender = errors.New(
		"identity: only the lender can remove this member",
	)
	ErrOrganizationApplicantRequired = errors.New("identity: only the applicant can withdraw")
)

// OrganizationKind は組織の種類（D-79、D-80）。
type OrganizationKind string

// 組織の種類。
const (
	OrganizationKindInvitation OrganizationKind = "invitation"
	OrganizationKindGitHubOrg  OrganizationKind = "github_org"
)

// OrganizationStatus は招待制の組織の申請の状態。却下・取り下げた申請は残らない（D-79）。
type OrganizationStatus string

// 組織の状態。
const (
	OrganizationStatusPending  OrganizationStatus = "pending"
	OrganizationStatusApproved OrganizationStatus = "approved"
)

// GoogleAccountMode は招待制の組織での Google のアカウントの扱い（D-78）。
type GoogleAccountMode string

// Google のアカウントの扱い。
const (
	GoogleAccountsInvitedOnly GoogleAccountMode = "invited_only"
	GoogleAccountsWorkspace   GoogleAccountMode = "workspace"
)

// GoogleAccounts は「招待した人だけ」か「Workspace 全体」とそのドメインを表す。
type GoogleAccounts struct {
	mode   GoogleAccountMode
	domain string
}

// NewGoogleAccounts は workspace にだけドメインを求め、ドメインを小文字にそろえる。
func NewGoogleAccounts(mode GoogleAccountMode, domain string) (GoogleAccounts, error) {
	switch mode {
	case GoogleAccountsInvitedOnly:
		if domain != "" {
			return GoogleAccounts{}, ErrInvalidGoogleAccounts
		}

		return GoogleAccounts{mode: mode, domain: ""}, nil
	case GoogleAccountsWorkspace:
		normalized := strings.ToLower(strings.TrimSpace(domain))
		if !validWorkspaceDomain(normalized) {
			return GoogleAccounts{}, ErrInvalidGoogleAccounts
		}

		return GoogleAccounts{mode: mode, domain: normalized}, nil
	default:
		return GoogleAccounts{}, ErrInvalidGoogleAccounts
	}
}

func validWorkspaceDomain(domain string) bool {
	if domain == "" || len(domain) > maxWorkspaceDomainBytes {
		return false
	}

	labels := strings.Split(domain, ".")
	if len(labels) < minWorkspaceDomainLabels {
		return false
	}

	for _, label := range labels {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}

		for _, character := range label {
			if (character < 'a' || character > 'z') && (character < '0' || character > '9') &&
				character != '-' {
				return false
			}
		}
	}

	return true
}

// Mode は扱いの種類を返す。
func (g GoogleAccounts) Mode() GoogleAccountMode { return g.mode }

// Domain は workspace のときのドメインを返す。
func (g GoogleAccounts) Domain() string { return g.domain }

// WorkspaceDomain は「Workspace 全体」のときだけドメインを返す。ドメインの重複の確認に使う。
func (g GoogleAccounts) WorkspaceDomain() string {
	if g.mode != GoogleAccountsWorkspace {
		return ""
	}

	return g.domain
}

// GitHubOrg は連携する GitHub の Org。数値の ID で連携し、名前は表示だけに使う（D-80）。
type GitHubOrg struct {
	id   string
	name string
}

// NewGitHubOrg は数値の ID を求める。
func NewGitHubOrg(id, name string) (GitHubOrg, error) {
	if !isDecimal(id) || strings.TrimSpace(name) == "" {
		return GitHubOrg{}, ErrInvalidGitHubOrg
	}

	return GitHubOrg{id: id, name: name}, nil
}

func isDecimal(value string) bool {
	if value == "" {
		return false
	}

	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}

	return true
}

// ID は Org の数値の ID を返す。
func (g GitHubOrg) ID() string { return g.id }

// Name は読んだときの Org の名前を返す。
func (g GitHubOrg) Name() string { return g.name }

// MembershipRoute は組織への所属の経路（D-78、D-80）。
type MembershipRoute string

// 所属の経路。
const (
	MembershipRouteInvitation      MembershipRoute = "invitation"
	MembershipRouteGitHubOrg       MembershipRoute = "github_org"
	MembershipRouteWorkspaceDomain MembershipRoute = "workspace_domain"
)

// Membership は1つの経路による所属。招待の経路は確かめた時刻を持たない。
type Membership struct {
	route      MembershipRoute
	verifiedAt time.Time
}

// RestoreMembership は保存済みの所属を再構築する。Repository だけが呼ぶ。
func RestoreMembership(route MembershipRoute, verifiedAt time.Time) Membership {
	return Membership{route: route, verifiedAt: verifiedAt.UTC()}
}

// Route は経路を返す。
func (m Membership) Route() MembershipRoute { return m.route }

// VerifiedAt は所属を最後に確かめた時刻を返す。招待の経路ではゼロ値。
func (m Membership) VerifiedAt() time.Time { return m.verifiedAt }

// Active は now の時点でこの経路の所属が有効かを返す。
func (m Membership) Active(now time.Time) bool {
	switch m.route {
	case MembershipRouteInvitation:
		return true
	case MembershipRouteGitHubOrg:
		return !m.verifiedAt.IsZero() && now.Before(m.verifiedAt.Add(githubOrgMembershipLifetime))
	case MembershipRouteWorkspaceDomain:
		return !m.verifiedAt.IsZero() && now.Before(m.verifiedAt.Add(workspaceMembershipLifetime))
	default:
		return false
	}
}

func validOrganizationText(value string, maxRunes int) bool {
	count := utf8.RuneCountInString(value)

	return count > 0 && count <= maxRunes && strings.TrimSpace(value) != "" &&
		strings.IndexFunc(value, func(character rune) bool {
			return unicode.IsControl(character) && character != '\n' ||
				unicode.Is(unicode.Cf, character)
		}) < 0
}
