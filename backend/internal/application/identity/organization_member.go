package identity

import (
	"context"
	"errors"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// ListOrganizationMembers は所属が有効なメンバーと貸し手に、メンバーと所属の経路を返す。
func (s *OrganizationMemberService) ListOrganizationMembers(
	ctx context.Context,
	caller appactor.Principal,
	id string,
) ([]OrganizationMemberView, error) {
	views := make([]OrganizationMemberView, 0)
	err := s.organizationTransact(ctx, caller, "organization.member.list", id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			organization, err := visibleOrganization(ctx, tx, actor, id, now)
			if err != nil {
				return err
			}

			views, err = memberViews(ctx, tx, organization.Members(), now)

			return err
		})

	return views, err
}

// CreateOrganizationInvitation は招待先の利用者を登録し、組織への招待リンクを発行する（D-58、D-82）。
func (s *OrganizationMemberService) CreateOrganizationInvitation(
	ctx context.Context,
	caller appactor.Principal,
	id, displayName string,
) (OrganizationInvitationView, error) {
	var view OrganizationInvitationView

	err := s.organizationTransact(ctx, caller, "organization.invitation.issue", id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			organization, err := managedOrganization(ctx, tx, actor, id, now)
			if err != nil {
				return err
			}

			eligible, err := eligibleOrganizationAdmins(ctx, tx, &organization, now)
			if err != nil {
				return err
			}

			err = organization.CheckInvitationIssuance(now, eligible)
			if err != nil {
				return err
			}

			user, err := domain.NewUser(
				domain.UserID(s.invitations.secrets.NewID()),
				displayName,
				domain.RoleBorrower,
			)
			if err != nil {
				return err
			}

			err = tx.AddUser(ctx, user)
			if err != nil {
				return err
			}

			invite, err := s.invitations.issueInvitation(ctx, tx, now, user.ID(), organization.ID())
			view = OrganizationInvitationView{
				UserID:      string(user.ID()),
				DisplayName: user.DisplayName(),
				Invitation:  invite,
			}

			return err
		})
	if err != nil {
		return OrganizationInvitationView{}, err
	}

	return view, nil
}

// LookupGitHubUser は組織の管理者と貸し手に、加える相手の GitHub のアカウントを返す。
// 権限を確かめてから、トランザクションの外で GitHub を読む。
func (s *OrganizationMemberService) LookupGitHubUser(
	ctx context.Context,
	caller appactor.Principal,
	id, login string,
) (GitHubAccount, error) {
	const action = "organization.github_user.lookup"

	err := s.authorizeOrganization(ctx, caller, action, id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			_, err := managedOrganization(ctx, tx, actor, id, now)

			return err
		})
	if err != nil {
		return GitHubAccount{}, err
	}

	account, err := s.findGitHubUser(func(users GitHubUsers) (GitHubAccount, error) {
		return users.FindByLogin(ctx, login)
	})
	s.recordManagement(ctx, caller, action, id, err)

	if err != nil {
		return GitHubAccount{}, err
	}

	return account, nil
}

func (s *OrganizationMemberService) findGitHubUser(
	find func(GitHubUsers) (GitHubAccount, error),
) (GitHubAccount, error) {
	account, err := find(s.githubUsers)
	if errors.Is(err, ErrGitHubUserNotFound) {
		return GitHubAccount{}, apperror.NotFound("github_user.not_found")
	}

	if errors.Is(err, ErrGitHubUnavailable) {
		return GitHubAccount{}, apperror.ServiceUnavailable(
			"github.unavailable",
			"GitHub is unavailable; try again later",
			err,
		)
	}

	if err != nil {
		return GitHubAccount{}, err
	}

	return account, nil
}

// AddOrganizationMember は確かめた GitHub のアカウントを数値の ID で外部 ID として登録し、
// 招待の経路で組織に加える（D-58）。既に紐付いた利用者がいれば、その利用者を加える。
func (s *OrganizationMemberService) AddOrganizationMember(
	ctx context.Context,
	caller appactor.Principal,
	id, githubUserID string,
) (OrganizationMemberView, error) {
	const action = "organization.member.add"

	// GitHub への問い合わせは transaction の外で行うため、先に追加できる組織かを確かめる。
	err := s.authorizeOrganization(ctx, caller, action, id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			return checkMemberAddition(ctx, tx, actor, id, now)
		})
	if err != nil {
		return OrganizationMemberView{}, err
	}

	account, err := s.findGitHubUser(func(users GitHubUsers) (GitHubAccount, error) {
		return users.FindByID(ctx, githubUserID)
	})
	if err != nil {
		s.recordManagement(ctx, caller, action, id, err)

		return OrganizationMemberView{}, err
	}

	var view OrganizationMemberView

	err = s.organizationTransact(ctx, caller, action, id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			var addErr error

			view, addErr = s.addGitHubMember(ctx, tx, actor, id, account, now)

			return addErr
		})

	return view, err
}

// checkMemberAddition は呼び出し元が管理する組織で、招待の経路のメンバーを増やせるかを確かめる。
func checkMemberAddition(
	ctx context.Context,
	tx ManagementTransaction,
	actor organizationActor,
	id string,
	now time.Time,
) error {
	organization, err := managedOrganization(ctx, tx, actor, id, now)
	if err != nil {
		return err
	}

	eligible, err := eligibleOrganizationAdmins(ctx, tx, &organization, now)
	if err != nil {
		return err
	}

	return organization.CheckInvitationIssuance(now, eligible)
}

// addGitHubMember は確かめた GitHub のアカウントの利用者を組織に加え、保存したメンバーを返す。
// GitHub への問い合わせの間に状態が変わりうるため、組織と作成資格を読み直してから加える。
func (s *OrganizationMemberService) addGitHubMember(
	ctx context.Context,
	tx ManagementTransaction,
	actor organizationActor,
	id string,
	account GitHubAccount,
	now time.Time,
) (OrganizationMemberView, error) {
	organization, err := managedOrganization(ctx, tx, actor, id, now)
	if err != nil {
		return OrganizationMemberView{}, err
	}

	user, err := s.githubMemberUser(ctx, tx, account, now)
	if err != nil {
		return OrganizationMemberView{}, err
	}

	eligible, err := eligibleOrganizationAdmins(ctx, tx, &organization, now)
	if err != nil {
		return OrganizationMemberView{}, err
	}

	err = organization.AddGitHubAccount(user.ID(), now, eligible)
	if err != nil {
		return OrganizationMemberView{}, err
	}

	return saveOrganizationMemberView(ctx, tx, &organization, &user, now)
}

func (s *OrganizationMemberService) githubMemberUser(
	ctx context.Context,
	tx ManagementTransaction,
	account GitHubAccount,
	now time.Time,
) (domain.User, error) {
	user, err := tx.FindUserByExternalIdentity(ctx, GitHubIssuer, account.ID)
	if err == nil || !errors.Is(err, domain.ErrUserNotFound) {
		return user, err
	}

	name := account.Name
	userID := domain.UserID(s.invitations.secrets.NewID())

	user, err = domain.NewUser(userID, name, domain.RoleBorrower)
	if errors.Is(err, domain.ErrInvalidUser) {
		name = account.Login
		user, err = domain.NewUser(userID, name, domain.RoleBorrower)
	}

	if err != nil {
		return domain.User{}, err
	}

	link, err := domain.NewExternalIdentity(
		domain.ExternalIdentityID(s.invitations.secrets.NewID()),
		GitHubIssuer,
		account.ID,
		name,
		now,
	)
	if err != nil {
		return domain.User{}, err
	}

	err = user.LinkExternalIdentity(link)
	if err != nil {
		return domain.User{}, err
	}

	return user, tx.AddUser(ctx, user)
}

// UpdateOrganizationMember は組織の管理者を指名・解除する。指名できるのは組織を作れる立場の人（D-82）。
func (s *OrganizationMemberService) UpdateOrganizationMember(
	ctx context.Context,
	caller appactor.Principal,
	id, userID string,
	input UpdateOrganizationMemberInput,
) (OrganizationMemberView, error) {
	var view OrganizationMemberView

	err := s.organizationTransact(ctx, caller, "organization.member.update", id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			organization, err := managedOrganization(ctx, tx, actor, id, now)
			if err != nil {
				return err
			}

			target, err := tx.FindUser(ctx, domain.UserID(userID))
			if errors.Is(err, domain.ErrUserNotFound) {
				return domain.ErrOrganizationMemberNotFound
			}

			if err != nil {
				return err
			}

			err = changeAdmin(ctx, tx, &organization, &target, input, now)
			if err != nil {
				return err
			}

			member, _ := organization.Member(target.ID())
			view = memberView(&target, member, now, input.OrganizationAdmin)

			return tx.SaveOrganization(ctx, &organization)
		})

	return view, err
}

// RemoveOrganizationMember は組織の管理者と貸し手がメンバーを外す。本人は自分を外して抜けられる。
func (s *OrganizationMemberService) RemoveOrganizationMember(
	ctx context.Context,
	caller appactor.Principal,
	id, userID string,
) error {
	return s.organizationTransact(ctx, caller, "organization.member.remove", id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			var (
				organization domain.Organization
				err          error
			)

			if userID == caller.UserID {
				organization, err = visibleOrganization(ctx, tx, actor, id, now)
			} else {
				organization, err = managedOrganization(ctx, tx, actor, id, now)
			}

			if err != nil {
				return err
			}

			eligible, err := eligibleOrganizationAdmins(ctx, tx, &organization, now)
			if err != nil {
				return err
			}

			err = organization.RemoveMember(domain.UserID(userID), actor.lender, now, eligible)
			if err != nil {
				return err
			}

			return tx.SaveOrganization(ctx, &organization)
		})
}

func changeAdmin(
	ctx context.Context,
	tx ManagementTransaction,
	organization *domain.Organization,
	target *domain.User,
	input UpdateOrganizationMemberInput,
	now time.Time,
) error {
	if !input.OrganizationAdmin {
		eligible, err := eligibleOrganizationAdmins(ctx, tx, organization, now)
		if err != nil {
			return err
		}

		return organization.DismissAdmin(target.ID(), now, eligible)
	}

	organizations, err := tx.ListOrganizationsForUser(ctx, target.ID())
	if err != nil {
		return err
	}

	return organization.AppointAdmin(target, organizations, now)
}

// saveOrganizationMemberView reads eligibility after saving the new membership in the same transaction.
func saveOrganizationMemberView(
	ctx context.Context, tx ManagementTransaction, organization *domain.Organization,
	user *domain.User, now time.Time,
) (OrganizationMemberView, error) {
	err := tx.SaveOrganization(ctx, organization)
	if err != nil {
		return OrganizationMemberView{}, err
	}

	member, _ := organization.Member(user.ID())

	eligible, err := memberAdminEligible(ctx, tx, user, member, now)
	if err != nil {
		return OrganizationMemberView{}, err
	}

	return memberView(user, member, now, eligible), nil
}

func memberViews(
	ctx context.Context,
	tx ManagementTransaction,
	members []domain.OrganizationMember,
	now time.Time,
) ([]OrganizationMemberView, error) {
	views := make([]OrganizationMemberView, 0, len(members))

	for _, member := range members {
		user, err := tx.FindUser(ctx, member.UserID())
		if err != nil {
			return nil, err
		}

		eligible, err := memberAdminEligible(ctx, tx, &user, member, now)
		if err != nil {
			return nil, err
		}

		views = append(views, memberView(&user, member, now, eligible))
	}

	return views, nil
}

func memberView(
	user *domain.User,
	member domain.OrganizationMember,
	now time.Time,
	adminEligible bool,
) OrganizationMemberView {
	memberships := make([]MembershipView, 0, len(member.Memberships()))
	for _, membership := range member.Memberships() {
		memberships = append(memberships, MembershipView{
			Route:      string(membership.Route()),
			Active:     membership.Active(now),
			VerifiedAt: membership.VerifiedAt(),
		})
	}

	return OrganizationMemberView{
		UserID:                    string(user.ID()),
		DisplayName:               user.DisplayName(),
		OrganizationAdmin:         member.Admin() && member.Active(now) && adminEligible,
		OrganizationAdminAssigned: member.Admin(),
		Active:                    member.Active(now),
		Memberships:               memberships,
	}
}
