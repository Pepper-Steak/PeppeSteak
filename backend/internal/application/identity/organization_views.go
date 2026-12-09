package identity

import "time"

// GoogleAccountsInput は Google のアカウントの扱い。Domain は workspace のときだけ使う。
type GoogleAccountsInput struct {
	Mode   string
	Domain string
}

// ApplyOrganizationInput は招待制の組織の申請の内容。
type ApplyOrganizationInput struct {
	Name           string
	Purpose        string
	GoogleAccounts GoogleAccountsInput
}

// UpdateOrganizationMemberInput は組織の管理者の指名（true）か解除（false）。
type UpdateOrganizationMemberInput struct {
	OrganizationAdmin bool
}

// UpdateOrganizationInput は変える項目だけを持つ。
type UpdateOrganizationInput struct {
	GoogleAccounts            *GoogleAccountsInput
	WorkspaceMembersCanCreate *bool
}

// OrganizationView は組織のうち公開してよい内容。招待制だけの項目は GitHub の Org 連携の組織では空になる。
type OrganizationView struct {
	ID                        string
	Kind                      string
	Name                      string
	Purpose                   string
	Status                    string
	ApplicantID               string
	GoogleAccountsMode        string
	GoogleAccountsDomain      string
	WorkspaceMembersCanCreate bool
	GitHubOrgID               string
	GitHubOrgName             string
	MemberCount               int
	CreatedAt                 time.Time
}

// MembershipView は経路ごとの所属。VerifiedAt は招待の経路ではゼロ値。
type MembershipView struct {
	Route      string
	Active     bool
	VerifiedAt time.Time
}

// OrganizationMemberView はメンバーと所属の経路。
type OrganizationMemberView struct {
	OrganizationAdminAssigned bool
	UserID                    string
	DisplayName               string
	OrganizationAdmin         bool
	Active                    bool
	Memberships               []MembershipView
}

// OrganizationInvitationView は組織への招待で登録した利用者と、一度だけ返す招待リンク。
type OrganizationInvitationView struct {
	UserID      string
	DisplayName string
	Invitation  InvitationView
}

// GitHubInstallationView はインストール先の Org と、連携している組織の ID（未連携なら空）。
type GitHubInstallationView struct {
	Org            GitHubOrgRef
	OrganizationID string
}

// GitHubConversionView は GitHub の Org 連携に変えたときに失われるもの。
type GitHubConversionView struct {
	Confirmation          string
	RemovedMembers        []OrganizationMemberView
	OrganizationAdmins    int
	UnusedInvitationCount int
}
