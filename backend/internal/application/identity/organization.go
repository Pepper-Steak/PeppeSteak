package identity

import (
	"context"
	"errors"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// organizationActor は組織の操作を行う呼び出し元。貸し手か、組織の中の立場で権限が決まる。
type organizationActor struct {
	user   domain.User
	lender bool
}

// WithGitHub は GitHub の port をつなぐ。つながない場合、GitHub を読む操作は 501 になる。
func (s *ManagementService) WithGitHub(
	users GitHubUsers,
	installations GitHubInstallations,
) *ManagementService {
	s.githubUsers = users
	s.githubInstallations = installations

	return s
}

// organizationTransact は呼び出し元を読み直してから fn を実行し、結果を監査に残す。
func (s *ManagementService) organizationTransact(
	ctx context.Context,
	caller Principal,
	action, target string,
	fn func(tx ManagementTransaction, actor organizationActor, now time.Time) error,
) error {
	return s.transact(ctx, caller, action, target, "", func(tx ManagementTransaction) error {
		actor, err := loadOrganizationActor(ctx, tx, caller)
		if err != nil {
			return err
		}

		return fn(tx, actor, s.clock.Now())
	})
}

func loadOrganizationActor(
	ctx context.Context,
	tx ManagementTransaction,
	caller Principal,
) (organizationActor, error) {
	if caller.UserID == "" {
		return organizationActor{}, apperror.Unauthenticated()
	}

	user, err := tx.FindUser(ctx, domain.UserID(caller.UserID))
	if errors.Is(err, domain.ErrUserNotFound) {
		return organizationActor{}, apperror.Unauthenticated()
	}

	if err != nil {
		return organizationActor{}, err
	}

	return organizationActor{user: user, lender: user.Role() == domain.RoleOwner}, nil
}

func requireLender(actor organizationActor) error {
	if !actor.lender {
		return apperror.New(apperror.KindForbidden, "auth.owner_required", "owner required")
	}

	return nil
}

// visibleOrganization は所属が有効なメンバー（申請中の本人を含む）と貸し手にだけ組織を返す。
// それ以外には、存在しない組織と同じ 404 を返す。
func visibleOrganization(
	ctx context.Context,
	tx ManagementTransaction,
	actor organizationActor,
	id string,
	now time.Time,
) (domain.Organization, error) {
	organization, err := tx.FindOrganization(ctx, domain.OrganizationID(id))
	if err != nil {
		return domain.Organization{}, err
	}

	if !actor.lender && !organizationVisibleToBorrower(&organization, actor.user.ID(), now) {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}

	return organization, nil
}

func organizationVisibleToBorrower(
	organization *domain.Organization, userID domain.UserID, now time.Time,
) bool {
	return organization.IsActiveMember(userID, now) ||
		organization.Status() == domain.OrganizationStatusPending &&
			organization.ApplicantID() == userID
}

// managedOrganization は組織の管理者と貸し手にだけメンバーの管理を許す（D-82）。
func managedOrganization(
	ctx context.Context,
	tx ManagementTransaction,
	actor organizationActor,
	id string,
	now time.Time,
) (domain.Organization, error) {
	organization, err := visibleOrganization(ctx, tx, actor, id, now)
	if err != nil {
		return domain.Organization{}, err
	}

	if actor.lender {
		return organization, nil
	}

	eligible, err := canCreateOrganization(ctx, tx, &actor.user, now)
	if err != nil {
		return domain.Organization{}, err
	}

	if !eligible || !organization.HasActiveAdminRole(actor.user.ID(), now) {
		return domain.Organization{}, apperror.New(
			apperror.KindForbidden,
			"organization.admin_required",
			"organization administrator required",
		)
	}

	return organization, nil
}

// ListOrganizations は所属が有効な組織と、自分が申請して承認を待っている組織を返す。
func (s *ManagementService) ListOrganizations(
	ctx context.Context,
	caller Principal,
) ([]OrganizationView, error) {
	views := make([]OrganizationView, 0)
	err := s.organizationTransact(ctx, caller, "organization.list", "organizations",
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			organizations, err := tx.ListOrganizations(ctx)
			if err != nil {
				return err
			}

			for index := range organizations {
				if organizationVisibleToBorrower(&organizations[index], actor.user.ID(), now) {
					views = append(views, organizationView(&organizations[index], now))
				}
			}

			return nil
		})

	return views, err
}

// ApplyOrganization は招待制の組織を申請する。申請は1人1つまで（D-79）。
func (s *ManagementService) ApplyOrganization(
	ctx context.Context,
	caller Principal,
	input ApplyOrganizationInput,
) (OrganizationView, error) {
	var view OrganizationView

	err := s.organizationTransact(ctx, caller, "organization.apply", "organizations",
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			google, err := googleAccounts(input.GoogleAccounts)
			if err != nil {
				return err
			}

			organizations, err := tx.ListOrganizationsForUser(ctx, actor.user.ID())
			if err != nil {
				return err
			}

			if !domain.CanCreateOrganization(&actor.user, organizations, now) {
				return apperror.New(
					apperror.KindForbidden,
					"organization.creation_not_allowed",
					"you cannot create an organization",
				)
			}

			pending, err := tx.HasPendingOrganizationApplication(ctx, actor.user.ID())
			if err != nil {
				return err
			}

			if pending {
				return apperror.New(
					apperror.KindConflict,
					"organization.application_exists",
					"an application is already pending",
				)
			}

			organization, err := domain.ApplyOrganization(
				domain.OrganizationID(s.secrets.NewOrganizationID()),
				input.Name, input.Purpose, google, actor.user.ID(), now,
			)
			if err != nil {
				return err
			}

			view = organizationView(&organization, now)

			return tx.AddOrganization(ctx, &organization)
		})

	return view, err
}

// GetOrganization は所属が有効なメンバー、申請した本人、貸し手に組織を返す。
func (s *ManagementService) GetOrganization(
	ctx context.Context,
	caller Principal,
	id string,
) (OrganizationView, error) {
	var view OrganizationView

	err := s.organizationTransact(ctx, caller, "organization.get", id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			organization, err := visibleOrganization(ctx, tx, actor, id, now)
			if err != nil {
				return err
			}

			view = organizationView(&organization, now)

			return nil
		})

	return view, err
}

// WithdrawOrganizationApplication は申請した本人が承認の前に取り下げる。組織は残さない（D-79）。
func (s *ManagementService) WithdrawOrganizationApplication(
	ctx context.Context,
	caller Principal,
	id string,
) error {
	return s.organizationTransact(ctx, caller, "organization.withdraw", id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			organization, err := visibleOrganization(ctx, tx, actor, id, now)
			if err != nil {
				return err
			}

			err = organization.CheckWithdrawal(actor.user.ID())
			if err != nil {
				return err
			}

			return tx.DeleteOrganization(ctx, organization.ID())
		})
}

// ListOrganizationMembers は所属が有効なメンバーと貸し手に、メンバーと所属の経路を返す。
func (s *ManagementService) ListOrganizationMembers(
	ctx context.Context,
	caller Principal,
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
func (s *ManagementService) CreateOrganizationInvitation(
	ctx context.Context,
	caller Principal,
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
				domain.UserID(s.secrets.NewID()),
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

			invite, err := s.issueInvitation(ctx, tx, user.ID(), organization.ID())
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
func (s *ManagementService) LookupGitHubUser(
	ctx context.Context,
	caller Principal,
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

// authorizeOrganization は外部の読み取りの前に権限だけを確かめる。失敗したときだけ監査に残す。
func (s *ManagementService) authorizeOrganization(
	ctx context.Context,
	caller Principal,
	action, target string,
	check func(tx ManagementTransaction, actor organizationActor, now time.Time) error,
) error {
	err := s.store.Transact(ctx, func(tx ManagementTransaction) error {
		actor, err := loadOrganizationActor(ctx, tx, caller)
		if err != nil {
			return err
		}

		return check(tx, actor, s.clock.Now())
	})

	err = managementError(err)
	if err != nil {
		s.recordManagement(ctx, caller, action, target, err)
	}

	return err
}

func (s *ManagementService) findGitHubUser(
	find func(GitHubUsers) (GitHubAccount, error),
) (GitHubAccount, error) {
	if s.githubUsers == nil {
		return GitHubAccount{}, githubNotConnected()
	}

	account, err := find(s.githubUsers)
	if errors.Is(err, ErrGitHubUserNotFound) {
		return GitHubAccount{}, apperror.NotFound("github_user.not_found")
	}

	if err != nil {
		return GitHubAccount{}, err
	}

	return account, nil
}

// AddOrganizationMember は確かめた GitHub のアカウントを数値の ID で外部 ID として登録し、
// 招待の経路で組織に加える（D-58）。既に紐付いた利用者がいれば、その利用者を加える。
func (s *ManagementService) AddOrganizationMember(
	ctx context.Context,
	caller Principal,
	id, githubUserID string,
) (OrganizationMemberView, error) {
	const action = "organization.member.add"

	err := s.authorizeOrganization(ctx, caller, action, id,
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			organization, err := managedOrganization(ctx, tx, actor, id, now)
			if err != nil {
				return err
			}

			eligible, err := eligibleOrganizationAdmins(ctx, tx, &organization, now)
			if err != nil {
				return err
			}

			return organization.CheckInvitationIssuance(now, eligible)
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
			organization, findErr := managedOrganization(ctx, tx, actor, id, now)
			if findErr != nil {
				return findErr
			}

			user, findErr := s.githubMemberUser(ctx, tx, account, now)
			if findErr != nil {
				return findErr
			}

			eligible, findErr := eligibleOrganizationAdmins(ctx, tx, &organization, now)
			if findErr != nil {
				return findErr
			}

			findErr = organization.AddGitHubAccount(user.ID(), now, eligible)
			if findErr != nil {
				return findErr
			}

			view, findErr = saveOrganizationMemberView(ctx, tx, &organization, &user, now)

			return findErr
		})

	return view, err
}

func (s *ManagementService) githubMemberUser(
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
	userID := domain.UserID(s.secrets.NewID())

	user, err = domain.NewUser(userID, name, domain.RoleBorrower)
	if errors.Is(err, domain.ErrInvalidUser) {
		name = account.Login
		user, err = domain.NewUser(userID, name, domain.RoleBorrower)
	}

	if err != nil {
		return domain.User{}, err
	}

	link, err := domain.NewExternalIdentity(
		domain.ExternalIdentityID(s.secrets.NewID()),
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
func (s *ManagementService) UpdateOrganizationMember(
	ctx context.Context,
	caller Principal,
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
func (s *ManagementService) RemoveOrganizationMember(
	ctx context.Context,
	caller Principal,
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

func googleAccounts(input GoogleAccountsInput) (domain.GoogleAccounts, error) {
	google, err := domain.NewGoogleAccounts(domain.GoogleAccountMode(input.Mode), input.Domain)
	if err != nil {
		return domain.GoogleAccounts{}, apperror.Invalid(
			"googleAccounts",
			"organization.invalid_google_accounts",
			"workspace needs one domain; invited_only takes none",
		)
	}

	return google, nil
}

func githubNotConnected() error {
	return apperror.New(
		apperror.KindUnavailable,
		"github.not_connected",
		"GitHub is not connected",
	)
}

func organizationView(organization *domain.Organization, now time.Time) OrganizationView {
	google := organization.GoogleAccounts()

	return OrganizationView{
		ID:                        string(organization.ID()),
		Kind:                      string(organization.Kind()),
		Name:                      organization.Name(),
		Purpose:                   organization.Purpose(),
		Status:                    string(organization.Status()),
		ApplicantID:               string(organization.ApplicantID()),
		GoogleAccountsMode:        string(google.Mode()),
		GoogleAccountsDomain:      google.Domain(),
		WorkspaceMembersCanCreate: organization.WorkspaceMembersCanCreate(),
		GitHubOrgID:               organization.GitHubOrg().ID(),
		GitHubOrgName:             organization.GitHubOrg().Name(),
		MemberCount:               organization.ActiveMemberCount(now),
		CreatedAt:                 organization.CreatedAt(),
	}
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
