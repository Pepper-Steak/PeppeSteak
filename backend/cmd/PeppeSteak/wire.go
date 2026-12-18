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

	deps, err := newAPIDependencies(ctx, db, logger)
	if err != nil {
		return nil, nil, err
	}

	return newRootHandler(ctx, cfg, logger, deps, consoleFiles)
}

// newAPIDependencies は DB を移行し、API の各コンテキストが共有する依存を組み立てる。
func newAPIDependencies(
	ctx context.Context,
	db *sql.DB,
	logger *slog.Logger,
) (*apiDependencies, error) {
	err := migrateDatabase(ctx, db)
	if err != nil {
		return nil, err
	}

	clock := system.Clock{}
	users := infraidentity.NewRepository(db)
	access := appidentity.NewAccess(users, users)
	auditLogger := appaudit.NewService(infraidentity.NewAuditRecorder(db), logger)

	return &apiDependencies{
		db:    db,
		users: users,
		identity: appidentity.NewService(
			users,
			users,
			infraidentity.SSHKeyParser{},
			clock,
			infraidentity.RandomIDs{},
			auditLogger,
		),
		lendings: applending.NewService(
			infralending.NewStore(db),
			access,
			clock,
			infralending.RandomIDs{},
			auditLogger,
		),
		// 提供ホストの保存先は #209 で接続する。
		hosts: applending.NewHostService(
			unavailable.Store[applending.HostTransaction]{
				Reason: "compute host persistence is unavailable",
			},
			access,
			clock,
			auditLogger,
		),
		access: access,
		clock:  clock,
		audit:  auditLogger,
	}, nil
}

// newRootHandler は API・コンソール・開発用のログインを1つの handler にまとめる。
func newRootHandler(
	ctx context.Context,
	cfg config,
	logger *slog.Logger,
	deps *apiDependencies,
	consoleFiles fs.FS,
) (http.Handler, *appaudit.Service, error) {
	// Production IdP authentication and persistent session management are not implemented yet.
	sessions := infraidentity.NewDevSessions(
		deps.users,
		httpapi.SessionCookieName,
		cfg.allowedOrigin,
	)

	api, err := newAPIHandler(cfg, logger, sessions, deps)
	if err != nil {
		return nil, nil, err
	}

	root := http.NewServeMux()
	root.Handle("/api/v1/", api)
	root.Handle("/console/", newConsoleHandler(consoleFiles, cfg, logger))

	if cfg.devAuth {
		err := seedDevUsers(ctx, deps.users)
		if err != nil {
			return nil, nil, err
		}

		root.Handle("/dev/", requireDirectLoopback(sessions.LoginHandler()))
	}

	return root, deps.audit, nil
}

func newAPIHandler(
	cfg config,
	logger *slog.Logger,
	sessions *infraidentity.DevSessions,
	deps *apiDependencies,
) (http.Handler, error) {
	handler, err := httpapi.NewHandler(httpapi.Config{
		Server:         newAPIServer(deps),
		Authenticator:  sessions,
		AuditLogger:    deps.audit,
		TrustedProxies: cfg.trustedProxies,
		AllowedOrigin:  cfg.allowedOrigin,
		Logger:         logger,
	})
	if err != nil {
		return nil, fmt.Errorf("build API handler: %w", err)
	}

	return handler, nil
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

// apiDependencies は API の各コンテキストが共有する、組み立て済みの依存。
type apiDependencies struct {
	db       *sql.DB
	users    *infraidentity.Repository
	identity *appidentity.Service
	lendings *applending.Service
	hosts    *applending.HostService
	access   *appidentity.Access
	clock    appclock.Clock
	audit    *appaudit.Service
}

// newAPIServer は各コンテキストの handler を組み立てる。wireXxx はそれぞれ担当の handler だけを埋める。
func newAPIServer(deps *apiDependencies) httpapi.Server {
	var handlers httpapi.Handlers

	wireIdentity(deps, &handlers)
	wireLending(deps, &handlers)
	wireCompute(deps, &handlers)
	wirePublication(deps, &handlers)
	wireProcessManager(deps, &handlers)
	wireActionRequired(deps, &handlers)

	return httpapi.NewServer(handlers)
}

func wireIdentity(deps *apiDependencies, handlers *httpapi.Handlers) {
	handlers.Identity = presidentity.NewHandler(
		deps.identity,
		newManagementServices(deps.db, deps.audit),
		appidentity.SessionsNotConnected{},
	)
}

func wireLending(deps *apiDependencies, handlers *httpapi.Handlers) {
	handlers.Lending = preslending.NewHandler(deps.lendings)
	handlers.Hosts = preslending.NewHostHandler(deps.hosts)
}

func wireCompute(deps *apiDependencies, handlers *httpapi.Handlers) {
	vmQueries := appcompute.NewInstanceQueries(
		infracompute.NewInstanceReader(
			deps.db,
			infracompute.BastionSettings{Host: "", Port: 0, User: "", Fingerprint: ""},
		),
		deps.access,
		deps.clock,
	)
	// VM の保存先とテンプレートの登録先は #209 で接続する。
	vmStore := unavailable.Store[appcompute.Tx]{Reason: "VM persistence is unavailable"}
	adminQueries := appcompute.NewAdminInstanceQueries(
		appcompute.UnavailableInventory{},
		deps.access,
		deps.clock,
		deps.audit,
	)
	adminDeletion := appcompute.NewAdminDeletion(vmStore, deps.access, deps.clock, deps.audit)
	templateAdmin := appcompute.NewTemplateAdmin(
		unavailable.Store[appcompute.TemplateTx]{Reason: "template registry is unavailable"},
		appcompute.UnavailableTemplateSources{},
		deps.access,
		infracompute.RandomIDs{},
		deps.clock,
		deps.audit,
	)

	handlers.Compute = prescompute.NewHandler(appcompute.NewCatalog(appcompute.NoTemplates{}, nil))
	handlers.Instances = prescompute.Handler{Service: appcompute.NewService(vmStore, deps.clock)}
	handlers.TemplateAdmin = prescompute.NewTemplateAdminHandler(templateAdmin)
	handlers.VMQueries = prescompute.NewQueryHandler(vmQueries)
	handlers.AdminInstances = prescompute.NewAdminHandler(adminQueries, adminDeletion)
}

func wirePublication(deps *apiDependencies, handlers *httpapi.Handlers) {
	// Web 公開の保存先は #211 で接続する。
	queries := apppublication.NewQueries(
		apppublication.UnavailablePublicNames{},
		apppublication.UnavailableEndpoints{},
		deps.access,
		deps.clock,
	)
	adminQueries := apppublication.NewAdminEndpointQueries(
		apppublication.UnavailableLendingEndpoints{},
		deps.access,
		deps.clock,
		deps.audit,
	)
	registrations := apppublication.NewRegistrations(
		unavailable.Store[apppublication.RegistrationTx]{
			Reason: "publication persistence is unavailable",
		},
		deps.access,
		deps.clock,
		nil,
	)

	handlers.Publication = prespublication.NewHandler(queries)
	handlers.AdminEndpoints = prespublication.NewAdminHandler(adminQueries)
	handlers.PublicationRegistrations = prespublication.NewRegistrationHandler(registrations)
}

func wireProcessManager(deps *apiDependencies, handlers *httpapi.Handlers) {
	// Web 公開の Operation は、保存先を接続したとき（#211）に照会へ加える。
	operations := appprocessmanager.NewLegacyQueries(deps.access, deps.clock, deps.lendings)
	operationRetry := appprocessmanager.NewRetrier(
		appprocessmanager.UnavailableRetryStore{},
		deps.access,
		deps.clock,
	)

	handlers.OperationQueries = presprocessmanager.NewHandler(operations, operationRetry)
}

func wireActionRequired(deps *apiDependencies, handlers *httpapi.Handlers) {
	handlers.ActionRequired = presactions.NewHandler(
		appactions.NewService(appactions.UnavailableStore{}, deps.access, deps.clock, deps.audit),
	)
}

// newConsoleHandler gives the console the same request ID, source IP and access log as the API,
// so a failure to serve a file can be traced to the request and the client. The console is
// served without a session, so user_id in its logs is empty.
func newConsoleHandler(files fs.FS, cfg config, logger *slog.Logger) http.Handler {
	handler := console.NewHandler(files, logger)
	handler = httprequest.LogAccess(logger)(handler)
	handler = httprequest.WithSourceIP(cfg.trustedProxies)(handler)

	return httprequest.WithRequestID()(handler)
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
