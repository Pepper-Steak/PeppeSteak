package main

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"

	appactions "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actionrequired"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	appcompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	applending "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	appprocessmanager "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	apppublication "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/unavailable"
	infracompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	infraidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity"
	infralending "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/system"
	presactions "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/actionrequired"
	prescompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/console"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httprequest"
	presidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/identity"
	preslending "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/lending"
	presprocessmanager "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/processmanager"
	prespublication "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/publication"
)

// newHandler is the composition root: it migrates the database, builds each layer from the
// inside out (repository → use cases → HTTP handlers) and returns the root handler.
func newHandler(
	ctx context.Context,
	cfg config,
	db *sql.DB,
	logger *slog.Logger,
) (http.Handler, *appaudit.Service, error) {
	consoleFiles, err := console.Files()
	if err != nil {
		return nil, nil, err
	}

	if !console.Built(consoleFiles) {
		logger.Warn(
			console.NotBuiltMessage,
			slog.String("request_id", ""),
			slog.String("user_id", ""),
			slog.String("source_ip", ""),
		)
	}

	return newHandlerWithLending(ctx, cfg, db, logger, nil, nil, consoleFiles)
}

func newHandlerWithLending(
	ctx context.Context,
	cfg config,
	db *sql.DB,
	logger *slog.Logger,
	lendings *applending.Service,
	hosts *applending.HostService,
	consoleFiles fs.FS,
) (http.Handler, *appaudit.Service, error) {
	err := migrateDatabase(ctx, db)
	if err != nil {
		return nil, nil, err
	}

	users := infraidentity.NewRepository(db)
	borrowerAccess := infraidentity.NewLendingAccess(users, users, system.Clock{})
	auditRecorder := infraidentity.NewAuditRecorder(db)
	auditLogger := appaudit.NewService(auditRecorder, logger)
	clock := system.Clock{}

	if hosts == nil {
		// 提供ホストの保存先は #209 で接続する。
		hosts = applending.NewHostService(
			unavailable.Store[applending.HostTransaction]{
				Reason: "compute host persistence is unavailable",
			},
			borrowerAccess,
			clock,
			auditLogger,
		)
	}

	identityService := appidentity.NewService(
		users,
		infraidentity.SSHKeyParser{},
		clock,
		infraidentity.RandomIDs{},
		auditLogger,
	).WithOrganizations(users)
	if lendings == nil {
		lendings = applending.NewService(
			infralending.NewStore(db),
			borrowerAccess,
			clock,
			infralending.RandomIDs{},
			auditLogger,
		)
	}

	// Production IdP authentication and persistent session management are not implemented yet.
	sessions := infraidentity.NewDevSessions(users, httpapi.SessionCookieName, cfg.allowedOrigin)
	root := http.NewServeMux()
	root.Handle("/api/v1/", httpapi.NewHandler(httpapi.Config{
		Server: newAPIServer(
			db,
			identityService,
			lendings,
			hosts,
			borrowerAccess,
			clock,
			auditLogger,
		),
		Authenticator:  sessions,
		AuditLogger:    auditLogger,
		TrustedProxies: cfg.trustedProxies,
		AllowedOrigin:  cfg.allowedOrigin,
		Logger:         logger,
	}))

	root.Handle("/console/", newConsoleHandler(consoleFiles, cfg, logger))

	if cfg.devAuth {
		err := seedDevUsers(ctx, users)
		if err != nil {
			return nil, nil, err
		}

		root.Handle("/dev/", requireDirectLoopback(sessions.LoginHandler()))
	}

	return root, auditLogger, nil
}

func migrateDatabase(ctx context.Context, db *sql.DB) error {
	migrations, err := infraidentity.Migrations()
	if err != nil {
		return fmt.Errorf("load identity migrations: %w", err)
	}

	lendingMigrations, err := infralending.Migrations()
	if err != nil {
		return err
	}

	computeMigrations, err := infracompute.Migrations()
	if err != nil {
		return err
	}

	err = database.MigrateAll(ctx, db,
		database.Migration{Scope: infraidentity.MigrationScope, Files: migrations},
		database.Migration{Scope: infralending.MigrationScope, Files: lendingMigrations},
		database.Migration{Scope: infracompute.MigrationScope, Files: computeMigrations},
	)
	if err != nil {
		return fmt.Errorf("migrate identity, lending and compute: %w", err)
	}

	return nil
}

func newAPIServer(
	db *sql.DB,
	identity *appidentity.Service,
	lendings *applending.Service,
	hosts *applending.HostService,
	borrowerAccess *infraidentity.LendingAccess,
	current appclock.Clock,
	audit *appaudit.Service,
) httpapi.Server {
	identityHandlers := wireIdentity(db, identity, audit)
	lendingHandlers := wireLending(lendings, hosts)
	computeHandlers := wireCompute(db, borrowerAccess, current, audit)
	publicationHandlers := wirePublication(borrowerAccess, current)
	processHandlers := wireProcessManager(borrowerAccess, current, lendings)
	actionHandlers := wireActionRequired(identity, current)

	return httpapi.NewServer(httpapi.Handlers{
		Identity:                 identityHandlers.Identity,
		Lending:                  lendingHandlers.Lending,
		Hosts:                    lendingHandlers.Hosts,
		Compute:                  computeHandlers.Compute,
		Instances:                computeHandlers.Instances,
		TemplateAdmin:            computeHandlers.TemplateAdmin,
		VMQueries:                computeHandlers.VMQueries,
		AdminInstances:           computeHandlers.AdminInstances,
		Publication:              publicationHandlers.Publication,
		PublicationRegistrations: publicationHandlers.PublicationRegistrations,
		OperationQueries:         processHandlers.OperationQueries,
		ActionRequired:           actionHandlers.ActionRequired,
	})
}

func wireIdentity(
	db *sql.DB,
	service *appidentity.Service,
	audit *appaudit.Service,
) httpapi.Handlers {
	var handlers httpapi.Handlers

	handlers.Identity = presidentity.NewHandler(service, newManagementServices(db, audit), false)

	return handlers
}

func wireLending(lendings *applending.Service, hosts *applending.HostService) httpapi.Handlers {
	var handlers httpapi.Handlers

	handlers.Lending = preslending.NewHandler(lendings)
	handlers.Hosts = preslending.NewHostHandler(hosts)

	return handlers
}

func wireCompute(
	db *sql.DB,
	access *infraidentity.LendingAccess,
	current appclock.Clock,
	audit *appaudit.Service,
) httpapi.Handlers {
	vmQueries := appcompute.NewInstanceQueries(
		infracompute.NewInstanceReader(
			db,
			infracompute.BastionSettings{Host: "", Port: 0, User: "", Fingerprint: ""},
		),
		access,
		current,
	)
	// VM の保存先とテンプレートの登録先は #209 で接続する。
	vmStore := unavailable.Store[appcompute.Tx]{Reason: "VM persistence is unavailable"}
	adminQueries := appcompute.NewAdminInstanceQueries(
		appcompute.UnavailableInventory{},
		access,
		system.Clock{},
		audit,
	)
	adminDeletion := appcompute.NewAdminDeletion(vmStore, system.Clock{}, audit)
	// テンプレートの管理は保存先・Proxmox の読み取り・ID の生成がそろって初めて動くため、
	// TemplateAdmin は3つのどれかが nil なら、貸し手の確認の後に 501 を返す。
	templateAdmin := appcompute.NewTemplateAdmin(
		nil,
		nil,
		access,
		nil,
		system.Clock{},
		audit,
	)

	var handlers httpapi.Handlers

	handlers.Compute = prescompute.NewHandler(appcompute.NewCatalog(appcompute.NoTemplates{}, nil))
	handlers.Instances = prescompute.Handler{Service: appcompute.NewService(vmStore, current)}
	handlers.TemplateAdmin = prescompute.NewTemplateAdminHandler(templateAdmin)
	handlers.VMQueries = prescompute.NewQueryHandler(vmQueries)
	handlers.AdminInstances = prescompute.NewAdminHandler(adminQueries, adminDeletion)

	return handlers
}

func wirePublication(
	access *infraidentity.LendingAccess,
	current appclock.Clock,
) httpapi.Handlers {
	// Web 公開の保存先は #211 で接続する。
	queries := apppublication.NewQueries(
		apppublication.UnavailablePublicNames{},
		apppublication.UnavailableEndpoints{},
		access,
		current,
	)
	registrations := apppublication.NewRegistrations(
		unavailable.Store[apppublication.RegistrationTx]{
			Reason: "publication persistence is unavailable",
		},
		access,
		current,
		nil,
	)

	var handlers httpapi.Handlers

	handlers.Publication = prespublication.NewHandler(queries)
	handlers.PublicationRegistrations = prespublication.NewRegistrationHandler(registrations)

	return handlers
}

func wireProcessManager(
	access *infraidentity.LendingAccess,
	current appclock.Clock,
	lendings *applending.Service,
) httpapi.Handlers {
	// Web 公開の Operation は、保存先を接続したとき（#211）に照会へ加える。
	operations := appprocessmanager.NewLegacyQueries(access, current, lendings)
	operationRetry := appprocessmanager.NewRetrier(
		appprocessmanager.UnavailableRetryStore{},
		access,
		current,
	)

	var handlers httpapi.Handlers

	handlers.OperationQueries = presprocessmanager.NewHandler(operations).WithRetry(operationRetry)

	return handlers
}

func wireActionRequired(identity *appidentity.Service, current appclock.Clock) httpapi.Handlers {
	var handlers httpapi.Handlers

	handlers.ActionRequired = presactions.NewHandler(
		appactions.NewService(appactions.UnavailableStore{}, identity, current),
	)

	return handlers
}

// newConsoleHandler gives the console the same request ID, source IP and access log as the API,
// so a failure to serve a file can be traced to the request and the client. The console is
// served without a session, so user_id in its logs is empty.
func newConsoleHandler(files fs.FS, cfg config, logger *slog.Logger) http.Handler {
	handler := console.NewHandler(files, logger)
	handler = httprequest.LogAccess(logger)(handler)
	handler = httprequest.WithSourceIP(cfg.trustedProxies)(handler)

	return httprequest.WithRequestID(logger)(handler)
}

func newManagementServices(
	db *sql.DB,
	audit *appaudit.Service,
) presidentity.ManagementServices {
	// GitHub App のインストール先は App の秘密鍵が要る（#59、#173）。つなぐまで 501 を返す。
	store := infraidentity.NewManagementStore(db)
	clock := system.Clock{}
	secrets := infraidentity.InvitationSecrets{}
	githubUsers := infraidentity.NewGitHubUsers(http.DefaultClient, "https://api.github.com")

	return presidentity.ManagementServices{
		Users: appidentity.NewManagementService(store, clock, secrets, audit),
		Organizations: appidentity.NewOrganizationService(
			store,
			clock,
			secrets,
			audit,
		),
		Members: appidentity.NewOrganizationMemberService(
			store,
			clock,
			secrets,
			audit,
			githubUsers,
		),
		OrganizationAdmin: appidentity.NewOrganizationAdminService(
			store,
			clock,
			secrets,
			audit,
			appidentity.GitHubNotConnected{},
		),
	}
}
