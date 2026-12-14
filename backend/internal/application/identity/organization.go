package identity

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/retry"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
)

// organizationActor は組織の操作を行う呼び出し元。貸し手か、組織の中の立場で権限が決まる。
type organizationActor struct {
	user   domain.User
	lender bool
}

// organizationTransact は呼び出し元を読み直してから fn を実行し、結果を監査に残す。
func (s *organizationSupport) organizationTransact(
	ctx context.Context,
	caller appactor.Principal,
	action, target string,
	fn func(tx ManagementTransaction, actor organizationActor, now time.Time) error,
) error {
	return s.organizationTransactFor(ctx, &auditSubject{caller: caller, target: target}, action, fn)
}

// organizationTransactFor は organizationTransact と同じで、callback の後の subject を監査に残す。
func (s *organizationSupport) organizationTransactFor(
	ctx context.Context,
	subject *auditSubject,
	action string,
	fn func(tx ManagementTransaction, actor organizationActor, now time.Time) error,
) error {
	caller := subject.caller

	return s.transactFor(
		ctx,
		subject,
		action,
		managementAuthorizationNone,
		func(tx ManagementTransaction) error {
			actor, err := loadOrganizationActor(ctx, tx, caller)
			if err != nil {
				return err
			}

			return fn(tx, actor, s.clock.Now())
		},
	)
}

func loadOrganizationActor(
	ctx context.Context,
	tx ManagementTransaction,
	caller appactor.Principal,
) (organizationActor, error) {
	user, err := findCallerUser(ctx, tx, caller)
	if err != nil {
		return organizationActor{}, err
	}

	return organizationActor{user: user, lender: user.Role() == domain.RoleOwner}, nil
}

func requireOrganizationLender(actor organizationActor) error {
	if !actor.lender {
		return apperror.New(
			apperror.KindForbidden,
			apperror.CodeAuthOwnerRequired,
			"owner required",
		)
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
func (s *OrganizationService) ListOrganizations(
	ctx context.Context,
	caller appactor.Principal,
) ([]OrganizationView, error) {
	views := make([]OrganizationView, 0)
	err := s.organizationTransact(ctx, caller, "organization.list", "organizations",
		func(tx ManagementTransaction, actor organizationActor, now time.Time) error {
			organizations, err := tx.ListOrganizations(ctx)
			if err != nil {
				return err
			}

			views = make([]OrganizationView, 0, len(organizations))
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
func (s *OrganizationService) ApplyOrganization(
	ctx context.Context,
	caller appactor.Principal,
	input ApplyOrganizationInput,
) (OrganizationView, error) {
	var view OrganizationView

	subject := auditSubject{caller: caller, target: "organizations"}

	err := s.organizationTransactFor(ctx, &subject, "organization.apply",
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
				domain.OrganizationID(s.invitations.secrets.NewOrganizationID()),
				input.Name, input.Purpose, google, actor.user.ID(), now,
			)
			if err != nil {
				return err
			}

			view = organizationView(&organization, now)
			subject.target = string(organization.ID())

			return tx.AddOrganization(ctx, &organization)
		})

	return view, err
}

// GetOrganization は所属が有効なメンバー、申請した本人、貸し手に組織を返す。
func (s *OrganizationService) GetOrganization(
	ctx context.Context,
	caller appactor.Principal,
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
func (s *OrganizationService) WithdrawOrganizationApplication(
	ctx context.Context,
	caller appactor.Principal,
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

// authorizeOrganization は外部の読み取りの前に権限だけを確かめる。失敗したときだけ監査に残す。
func (s *organizationSupport) authorizeOrganization(
	ctx context.Context,
	caller appactor.Principal,
	action, target string,
	check func(tx ManagementTransaction, actor organizationActor, now time.Time) error,
) error {
	err := retry.Run(domain.ErrVersionConflict, func() error {
		return s.store.Transact(ctx, func(tx ManagementTransaction) error {
			actor, err := loadOrganizationActor(ctx, tx, caller)
			if err != nil {
				return err
			}

			return check(tx, actor, s.clock.Now())
		})
	})

	err = managementError(err)
	if err != nil {
		s.recordManagement(ctx, caller, action, target, err)
	}

	return err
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
