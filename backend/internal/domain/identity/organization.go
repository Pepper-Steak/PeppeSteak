package identity

import (
	"slices"
	"time"
)

// OrganizationMember は組織のメンバーと、経路ごとの所属を表す。
type OrganizationMember struct {
	userID      UserID
	admin       bool
	memberships []Membership
}

// RestoreOrganizationMember は保存済みのメンバーを再構築する。Repository だけが呼ぶ。
func RestoreOrganizationMember(
	userID UserID,
	admin bool,
	memberships []Membership,
) OrganizationMember {
	return OrganizationMember{userID: userID, admin: admin, memberships: slices.Clone(memberships)}
}

// UserID はメンバーの利用者 ID を返す。
func (m OrganizationMember) UserID() UserID { return m.userID }

// Admin は組織の管理者かを返す（D-82）。
func (m OrganizationMember) Admin() bool { return m.admin }

// Memberships は経路ごとの所属のコピーを返す。
func (m OrganizationMember) Memberships() []Membership { return slices.Clone(m.memberships) }

// Active は有効な経路が1つでもあるかを返す。
func (m OrganizationMember) Active(now time.Time) bool {
	return slices.ContainsFunc(m.memberships, func(value Membership) bool {
		return value.Active(now)
	})
}

// HasRoute は経路を持つかを返す。
func (m OrganizationMember) HasRoute(route MembershipRoute) bool {
	return slices.ContainsFunc(m.memberships, func(value Membership) bool {
		return value.route == route
	})
}

// OrganizationSnapshot は Repository が組織を再構築するための値。
type OrganizationSnapshot struct {
	ID                 OrganizationID
	Kind               OrganizationKind
	Name               string
	Purpose            string
	Status             OrganizationStatus
	ApplicantID        UserID
	GoogleAccounts     GoogleAccounts
	WorkspaceCanCreate bool
	GitHubOrg          GitHubOrg
	Members            []OrganizationMember
	Excluded           []UserID
	CreatedAt          time.Time
	Version            int
}

// Organization は借り手としての組織の集約（D-79〜D-82）。
// 申請・承認・メンバー・組織の管理者・除外・GitHub の Org 連携の不変条件を守る。
type Organization struct {
	id                 OrganizationID
	kind               OrganizationKind
	name               string
	purpose            string
	status             OrganizationStatus
	applicantID        UserID
	googleAccounts     GoogleAccounts
	workspaceCanCreate bool
	githubOrg          GitHubOrg
	members            []OrganizationMember
	excluded           []UserID
	createdAt          time.Time
	version            int
}

// ApplyOrganization は招待制の組織の申請を作る。申請した人が最初の組織の管理者になる（D-82）。
func ApplyOrganization(
	id OrganizationID,
	name, purpose string,
	google GoogleAccounts,
	applicant UserID,
	now time.Time,
) (Organization, error) {
	if id == "" || applicant == "" || now.IsZero() || google.mode == "" {
		return Organization{}, ErrInvalidOrganization
	}

	if !validOrganizationText(name, maxOrganizationNameRunes) {
		return Organization{}, ErrInvalidOrganizationName
	}

	if !validOrganizationText(purpose, maxOrganizationPurposeRunes) {
		return Organization{}, ErrInvalidOrganizationPurpose
	}

	return Organization{
		id:                 id,
		kind:               OrganizationKindInvitation,
		name:               name,
		purpose:            purpose,
		status:             OrganizationStatusPending,
		applicantID:        applicant,
		googleAccounts:     google,
		workspaceCanCreate: false,
		githubOrg:          GitHubOrg{id: "", name: ""},
		members: []OrganizationMember{{
			userID:      applicant,
			admin:       true,
			memberships: []Membership{{route: MembershipRouteInvitation, verifiedAt: time.Time{}}},
		}},
		excluded:  nil,
		createdAt: now.UTC(),
		version:   1,
	}, nil
}

// NewGitHubOrganization は貸し手がインストール先から選んだ Org の組織を承認済みで作る（D-80）。
func NewGitHubOrganization(id OrganizationID, org GitHubOrg, now time.Time) (Organization, error) {
	if id == "" || org.id == "" || now.IsZero() {
		return Organization{}, ErrInvalidOrganization
	}

	return Organization{
		id:                 id,
		kind:               OrganizationKindGitHubOrg,
		name:               org.name,
		purpose:            "",
		status:             OrganizationStatusApproved,
		applicantID:        "",
		googleAccounts:     GoogleAccounts{mode: "", domain: ""},
		workspaceCanCreate: false,
		githubOrg:          org,
		members:            nil,
		excluded:           nil,
		createdAt:          now.UTC(),
		version:            1,
	}, nil
}

// RestoreOrganization は保存済みの組織を再構築する。Repository だけが呼ぶ。
func RestoreOrganization(snapshot *OrganizationSnapshot) Organization {
	return Organization{
		id:                 snapshot.ID,
		kind:               snapshot.Kind,
		name:               snapshot.Name,
		purpose:            snapshot.Purpose,
		status:             snapshot.Status,
		applicantID:        snapshot.ApplicantID,
		googleAccounts:     snapshot.GoogleAccounts,
		workspaceCanCreate: snapshot.WorkspaceCanCreate,
		githubOrg:          snapshot.GitHubOrg,
		members:            slices.Clone(snapshot.Members),
		excluded:           slices.Clone(snapshot.Excluded),
		createdAt:          snapshot.CreatedAt.UTC(),
		version:            snapshot.Version,
	}
}

// RestoreGoogleAccounts は保存済みの値を検証せずに再構築する。Repository だけが呼ぶ。
func RestoreGoogleAccounts(mode GoogleAccountMode, domain string) GoogleAccounts {
	return GoogleAccounts{mode: mode, domain: domain}
}

// RestoreGitHubOrg は保存済みの値を再構築する。Repository だけが呼ぶ。
func RestoreGitHubOrg(id, name string) GitHubOrg { return GitHubOrg{id: id, name: name} }

// ID は組織の ID を返す。
func (o *Organization) ID() OrganizationID { return o.id }

// Kind は組織の種類を返す。
func (o *Organization) Kind() OrganizationKind { return o.kind }

// Name は組織の名前を返す。
func (o *Organization) Name() string { return o.name }

// Purpose は申請の目的を返す。
func (o *Organization) Purpose() string { return o.purpose }

// Status は申請の状態を返す。
func (o *Organization) Status() OrganizationStatus { return o.status }

// Approved は承認済みかを返す。
func (o *Organization) Approved() bool { return o.status == OrganizationStatusApproved }

// ApplicantID は申請した利用者を返す。GitHub の Org 連携の組織では空。
func (o *Organization) ApplicantID() UserID { return o.applicantID }

// GoogleAccounts は Google のアカウントの扱いを返す。
func (o *Organization) GoogleAccounts() GoogleAccounts { return o.googleAccounts }

// WorkspaceMembersCanCreate は Workspace の経路で入った人が組織を作れるかを返す。
func (o *Organization) WorkspaceMembersCanCreate() bool { return o.workspaceCanCreate }

// GitHubOrg は連携した Org を返す。
func (o *Organization) GitHubOrg() GitHubOrg { return o.githubOrg }

// Members はメンバーのコピーを返す。
func (o *Organization) Members() []OrganizationMember { return slices.Clone(o.members) }

// Excluded は除外した利用者のコピーを返す（D-78）。
func (o *Organization) Excluded() []UserID { return slices.Clone(o.excluded) }

// CreatedAt は申請または作成の時刻を返す。
func (o *Organization) CreatedAt() time.Time { return o.createdAt }

// Version は楽観ロックに使う保存済みのバージョンを返す。
func (o *Organization) Version() int { return o.version }

// Member は利用者のメンバーとしての状態を返す。
func (o *Organization) Member(userID UserID) (OrganizationMember, bool) {
	index := o.memberIndex(userID)
	if index < 0 {
		return OrganizationMember{userID: "", admin: false, memberships: nil}, false
	}

	return o.members[index], true
}

// IsActiveMember は now の時点で所属が有効なメンバーかを返す。
func (o *Organization) IsActiveMember(userID UserID, now time.Time) bool {
	member, ok := o.Member(userID)

	return ok && member.Active(now)
}

// HasActiveAdminRole は保存された管理者の役割と有効な所属を持つかを返す。
// 操作を許可するには現在の作成資格も必要となる。
func (o *Organization) HasActiveAdminRole(userID UserID, now time.Time) bool {
	member, ok := o.Member(userID)

	return ok && member.admin && member.Active(now)
}

// ActiveMemberCount は所属が有効なメンバーの人数を返す。
func (o *Organization) ActiveMemberCount(now time.Time) int {
	count := 0

	for _, member := range o.members {
		if member.Active(now) {
			count++
		}
	}

	return count
}

// AdminCount は組織の管理者の人数を返す。
func (o *Organization) AdminCount() int {
	count := 0

	for _, member := range o.members {
		if member.admin {
			count++
		}
	}

	return count
}

// EligibleOrganizationAdmins は application が現在の立場から確認した作成資格を表す。
type EligibleOrganizationAdmins map[UserID]bool

// ActiveAdminCount は有効な所属と作成資格を持つ管理者の人数を返す。
func (o *Organization) ActiveAdminCount(now time.Time, eligible EligibleOrganizationAdmins) int {
	count := 0

	for _, member := range o.members {
		if member.admin && member.Active(now) && eligible[member.userID] {
			count++
		}
	}

	return count
}

// CheckWithdrawal は申請した本人だけが承認の前に取り下げられることを確かめる（D-79）。
func (o *Organization) CheckWithdrawal(caller UserID) error {
	if o.applicantID != caller {
		return ErrOrganizationApplicantRequired
	}

	if o.Approved() {
		return ErrOrganizationAlreadyApproved
	}

	return nil
}

// CheckRejection は承認の前の申請だけを却下できることを確かめる。
func (o *Organization) CheckRejection() error {
	if o.Approved() {
		return ErrOrganizationAlreadyApproved
	}

	return nil
}

// Approve は申請中の組織を承認し、Google のアカウントの扱いを決める（D-78、D-79）。
func (o *Organization) Approve(google GoogleAccounts, workspaceCanCreate bool) error {
	if o.Approved() {
		return ErrOrganizationAlreadyApproved
	}

	if google.mode == "" {
		return ErrInvalidGoogleAccounts
	}

	o.status = OrganizationStatusApproved
	o.googleAccounts = google
	o.workspaceCanCreate = workspaceCanCreate

	return nil
}

// UpdateSettings は招待制の組織の Google のアカウントの扱いを変える。nil の項目は変えない。
func (o *Organization) UpdateSettings(google *GoogleAccounts, workspaceCanCreate *bool) error {
	if o.kind != OrganizationKindInvitation {
		return ErrWorkspaceNotSupported
	}

	if google != nil {
		if google.mode == "" {
			return ErrInvalidGoogleAccounts
		}

		if o.googleAccounts != *google {
			o.invalidateWorkspaceMemberships()
		}

		o.googleAccounts = *google
	}

	if workspaceCanCreate != nil {
		o.workspaceCanCreate = *workspaceCanCreate
	}

	return nil
}

// CheckInvitationIssuance は招待リンクの発行と GitHub のアカウントの追加ができるかを確かめる。
// 承認の前と組織の管理者がいない組織は招待を止める（D-79、D-82）。
func (o *Organization) CheckInvitationIssuance(
	now time.Time,
	eligible EligibleOrganizationAdmins,
) error {
	switch {
	case o.kind != OrganizationKindInvitation:
		return ErrInvitationNotSupported
	case !o.Approved():
		return ErrOrganizationNotApproved
	case o.ActiveAdminCount(now, eligible) == 0:
		return ErrOrganizationAdminMissing
	default:
		return nil
	}
}

// AdmitInvitedMember は招待の経路で加える。既に招待の経路があれば何もしない。除外は解く。
func (o *Organization) AdmitInvitedMember(
	userID UserID,
	now time.Time,
	eligible EligibleOrganizationAdmins,
) error {
	err := o.CheckInvitationIssuance(now, eligible)
	if err != nil {
		return err
	}

	o.addInvitationRoute(userID)

	return nil
}

// AddGitHubAccount は確かめた GitHub のアカウントの利用者を招待の経路で加える（D-58）。
func (o *Organization) AddGitHubAccount(
	userID UserID,
	now time.Time,
	eligible EligibleOrganizationAdmins,
) error {
	err := o.CheckInvitationIssuance(now, eligible)
	if err != nil {
		return err
	}

	member, ok := o.Member(userID)
	if ok && member.HasRoute(MembershipRouteInvitation) {
		return ErrOrganizationMemberExists
	}

	o.addInvitationRoute(userID)

	return nil
}

// AppointAdmin は組織の管理者を指名する。指名できるのは組織を作れる立場のメンバー（D-82）。
// 立場は memberships（この組織を含む、その時点の利用者のすべての所属）から判断する。
func (o *Organization) AppointAdmin(
	user *User,
	memberships []UserMembership,
	now time.Time,
) error {
	index, err := o.adminTarget(user.ID())
	if err != nil {
		return err
	}

	if !o.members[index].Active(now) {
		return ErrMemberNotEligible
	}

	if !CanCreateOrganization(user, memberships, now) {
		return ErrMemberNotEligible
	}

	if o.members[index].admin {
		return nil
	}

	o.members = slices.Clone(o.members)
	o.members[index].admin = true

	return nil
}

// DismissAdmin は組織の管理者を解除する。最後の組織の管理者は解除できない（D-82）。
func (o *Organization) DismissAdmin(
	userID UserID,
	now time.Time,
	eligible EligibleOrganizationAdmins,
) error {
	index, err := o.adminTarget(userID)
	if err != nil {
		return err
	}

	if !o.members[index].admin {
		return nil
	}

	if eligible[userID] && o.members[index].Active(now) && o.ActiveAdminCount(now, eligible) == 1 {
		return ErrLastOrganizationAdmin
	}

	o.members = slices.Clone(o.members)
	o.members[index].admin = false

	return nil
}

// RemoveMember は招待と Workspace の経路の所属を外す。Workspace の経路で入った人は除外する（D-78）。
// GitHub の Org の経路は GitHub の側で外す。byLender は貸し手による操作か（D-80）。
func (o *Organization) RemoveMember(
	userID UserID,
	byLender bool,
	now time.Time,
	eligible EligibleOrganizationAdmins,
) error {
	if !o.Approved() {
		return ErrOrganizationNotApproved
	}

	index := o.memberIndex(userID)
	if index < 0 {
		return ErrOrganizationMemberNotFound
	}

	member := o.members[index]
	removable := member.HasRoute(MembershipRouteInvitation) ||
		member.HasRoute(MembershipRouteWorkspaceDomain)

	switch {
	case !removable:
		return ErrMemberManagedByGitHub
	case member.admin && eligible[userID] && member.Active(now) && o.ActiveAdminCount(now, eligible) == 1:
		return ErrLastOrganizationAdmin
	case o.kind == OrganizationKindGitHubOrg && !byLender:
		return ErrMemberRemovalRequiresLender
	}

	if member.HasRoute(MembershipRouteWorkspaceDomain) && !slices.Contains(o.excluded, userID) {
		o.excluded = append(slices.Clip(o.excluded), userID)
	}

	remaining := slices.DeleteFunc(member.Memberships(), func(value Membership) bool {
		return value.route != MembershipRouteGitHubOrg
	})

	o.members = slices.Clone(o.members)
	if len(remaining) == 0 {
		o.members = slices.Delete(o.members, index, index+1)

		return nil
	}

	o.members[index] = OrganizationMember{userID: userID, admin: false, memberships: remaining}

	return nil
}

// GitHubConversion は GitHub の Org 連携に変えたときに失われるもの（D-80）。
type GitHubConversion struct {
	RemovedMembers []OrganizationMember
	AdminCount     int
}

// PreviewGitHubConversion は何も変えずに、外れる人と役割がなくなる組織の管理者の人数を返す。
func (o *Organization) PreviewGitHubConversion() (GitHubConversion, error) {
	err := o.checkConversion()
	if err != nil {
		return GitHubConversion{}, err
	}

	removed := make([]OrganizationMember, 0)

	for _, member := range o.members {
		if !member.HasRoute(MembershipRouteInvitation) &&
			!member.HasRoute(MembershipRouteGitHubOrg) {
			removed = append(removed, member)
		}
	}

	return GitHubConversion{RemovedMembers: removed, AdminCount: o.AdminCount()}, nil
}

// ConvertToGitHub は招待制の組織を GitHub の Org 連携の組織に変える。逆向きには変えない（D-80）。
// 招待で入った人は残し、Workspace の経路と組織の管理者の役割と Workspace の設定をなくす。
func (o *Organization) ConvertToGitHub(org GitHubOrg) error {
	err := o.checkConversion()
	if err != nil {
		return err
	}

	if org.id == "" {
		return ErrInvalidGitHubOrg
	}

	members := make([]OrganizationMember, 0, len(o.members))

	for _, member := range o.members {
		remaining := slices.DeleteFunc(member.Memberships(), func(value Membership) bool {
			return value.route == MembershipRouteWorkspaceDomain
		})
		if len(remaining) == 0 {
			continue
		}

		members = append(
			members,
			OrganizationMember{userID: member.userID, admin: false, memberships: remaining},
		)
	}

	o.kind = OrganizationKindGitHubOrg
	o.githubOrg = org
	o.googleAccounts = GoogleAccounts{mode: "", domain: ""}
	o.workspaceCanCreate = false
	o.members = members

	return nil
}

// invalidateWorkspaceMemberships は設定変更で所属を失効させ、経路の記録は作成資格判定のために残す。
func (o *Organization) invalidateWorkspaceMemberships() {
	o.members = slices.Clone(o.members)

	for index := range o.members {
		member := &o.members[index]

		memberships := member.Memberships()
		for membershipIndex := range memberships {
			if memberships[membershipIndex].route == MembershipRouteWorkspaceDomain {
				memberships[membershipIndex].verifiedAt = time.Time{}
			}
		}

		member.memberships = memberships
	}
}

func (o *Organization) memberIndex(userID UserID) int {
	return slices.IndexFunc(o.members, func(member OrganizationMember) bool {
		return member.userID == userID
	})
}

func (o *Organization) addInvitationRoute(userID UserID) {
	o.excluded = slices.DeleteFunc(slices.Clone(o.excluded), func(id UserID) bool {
		return id == userID
	})
	route := Membership{route: MembershipRouteInvitation, verifiedAt: time.Time{}}

	index := o.memberIndex(userID)
	if index < 0 {
		o.members = append(slices.Clip(o.members), OrganizationMember{
			userID:      userID,
			admin:       false,
			memberships: []Membership{route},
		})

		return
	}

	if o.members[index].HasRoute(MembershipRouteInvitation) {
		return
	}

	o.members = slices.Clone(o.members)
	o.members[index].memberships = append(slices.Clip(o.members[index].memberships), route)
}

func (o *Organization) checkConversion() error {
	switch {
	case o.kind == OrganizationKindGitHubOrg:
		return ErrAlreadyGitHubOrganization
	case !o.Approved():
		return ErrOrganizationNotApproved
	default:
		return nil
	}
}

func (o *Organization) adminTarget(userID UserID) (int, error) {
	if !o.Approved() {
		return -1, ErrOrganizationNotApproved
	}

	if o.kind != OrganizationKindInvitation {
		return -1, ErrAdminNotSupported
	}

	index := o.memberIndex(userID)
	if index < 0 {
		return -1, ErrOrganizationMemberNotFound
	}

	return index, nil
}

// CanCreateOrganization は利用者が招待制の組織を作れる立場かを、その時点の所属から判断する（D-79）。
// 個人招待の記録または組織への有効な招待があれば作れる。
// GitHub の Org の経路だけの人は作れず、Workspace の経路は組織の設定による（D-78）。
func CanCreateOrganization(user *User, memberships []UserMembership, now time.Time) bool {
	if user.Role() != RoleBorrower {
		return false
	}

	if user.PersonallyInvited() {
		return true
	}

	for index := range memberships {
		if memberships[index].userID == user.ID() &&
			memberships[index].permitsOrganizationCreation(now) {
			return true
		}
	}

	return false
}

func (o *Organization) permitsOrganizationCreation(userID UserID, now time.Time) bool {
	member, ok := o.Member(userID)
	if !ok {
		return false
	}

	for _, membership := range member.memberships {
		if !membership.Active(now) {
			continue
		}

		if membership.route == MembershipRouteInvitation && o.ApplicantID() != userID ||
			membership.route == MembershipRouteWorkspaceDomain && o.workspaceCanCreate {
			return true
		}
	}

	return false
}
