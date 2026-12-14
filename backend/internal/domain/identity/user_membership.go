package identity

import "time"

// UserMembership は利用者1人から見た組織の所属。組織の他のメンバーを持たないので組織の集約ではなく、
// 保存には使えない。
type UserMembership struct {
	organization Organization
	userID       UserID
}

// UserMemberships は userID がメンバーである組織ごとに、その利用者の所属だけを残した読み取り専用の
// 値を作る。メンバーでない組織は含めない。
func UserMemberships(userID UserID, organizations []Organization) []UserMembership {
	memberships := make([]UserMembership, 0, len(organizations))

	for index := range organizations {
		member, ok := organizations[index].Member(userID)
		if !ok {
			continue
		}

		organization := organizations[index]
		organization.members = []OrganizationMember{member}
		organization.excluded = nil

		memberships = append(
			memberships,
			UserMembership{organization: organization, userID: userID},
		)
	}

	return memberships
}

// OrganizationID は組織の ID を返す。
func (m *UserMembership) OrganizationID() OrganizationID { return m.organization.ID() }

// OrganizationName は組織の名前を返す。
func (m *UserMembership) OrganizationName() string { return m.organization.Name() }

// Approved は組織が承認済みかを返す。
func (m *UserMembership) Approved() bool { return m.organization.Approved() }

// Active は now の時点で所属が有効かを返す。
func (m *UserMembership) Active(now time.Time) bool {
	return m.organization.IsActiveMember(m.userID, now)
}

// ActiveAdmin は now の時点で組織の管理者の役割が有効かを返す。
func (m *UserMembership) ActiveAdmin(now time.Time) bool {
	return m.organization.HasActiveAdminRole(m.userID, now)
}

func (m *UserMembership) permitsOrganizationCreation(now time.Time) bool {
	return m.organization.permitsOrganizationCreation(m.userID, now)
}
