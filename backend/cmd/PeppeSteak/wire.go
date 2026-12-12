package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/textproto"

	appactions "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actionrequired"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	appclock "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	appcompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	applending "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	appprocessmanager "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	apppublication "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/publication"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	infracompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	infraidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent"
	infralending "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/lending"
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

	client := infraidentity.NewClient(db)
	users := infraidentity.NewRepository(client)
	borrowerAccess := infraidentity.NewLendingAccess(users, users, infraidentity.SystemClock{})
	auditRecorder := infraidentity.NewAuditRecorder(client)
	auditLogger := appaudit.NewService(auditRecorder, logger)
	clock := infraidentity.SystemClock{}

	if hosts == nil {
		hosts = applending.NewHostService(nil, borrowerAccess, clock, auditLogger)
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
			client,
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
	client *ent.Client,
	audit *appaudit.Service,
) httpapi.Server {
	// Bastion settings come from the infrastructure values decided in #169 and #212. They stay
	// empty until then, so the connection status remains "preparing".
	vmQueries := appcompute.NewInstanceQueries(
		infracompute.NewInstanceReader(
			db,
			infracompute.BastionSettings{Host: "", Port: 0, User: "", Fingerprint: ""},
		),
		borrowerAccess,
		current,
	)
	// Publication storage is supplied by #211; #10 supplies the shared Operation store.
	publications := apppublication.NewQueries(nil, nil, borrowerAccess, current)
	registrations := apppublication.NewRegistrations(nil, borrowerAccess, current, nil)
	// 終了した貸出に残った VM の一覧と削除。台帳と保存先は #10 がつなぐまで 501 を返す。
	adminQueries := appcompute.NewAdminInstanceQueries(
		nil,
		borrowerAccess,
		infraidentity.SystemClock{},
		audit,
	)
	adminDeletion := appcompute.NewAdminDeletion(nil, infraidentity.SystemClock{}, audit)
	operations := appprocessmanager.NewLegacyQueries(
		borrowerAccess,
		current,
		lendings,
		registrations,
	)
	operationRetry := appprocessmanager.NewRetrier(nil, borrowerAccess, current)
	// Issue #10 supplies the template registry store, the Proxmox reader and ID generation.
	// Until then the owner is authorized and the endpoints answer 501.
	templateAdmin := appcompute.NewTemplateAdmin(
		nil, nil, borrowerAccess, nil, infraidentity.SystemClock{}, audit,
	)
	// Issue #10 connects the sources for the lender's action list.
	actions := appactions.NewService(nil, identity, current)

	return httpapi.NewServer(httpapi.Handlers{
		Identity: presidentity.NewHandler(
			identity,
			newManagementServices(client, audit),
			false,
		),
		Lending: preslending.NewHandler(lendings),
		// #10 connects the #51 registry; #22 supplies approved fixed size definitions.
		Compute: prescompute.NewHandler(appcompute.NewCatalog(nil, nil)),
		// Issue #10 supplies the transactional VM store.
		Instances: prescompute.Handler{Service: appcompute.NewService(nil, current)},
		// #10 supplies the host store and Worker observations; until then the API answers 501.
		Hosts:                    preslending.NewHostHandler(hosts),
		TemplateAdmin:            prescompute.NewTemplateAdminHandler(templateAdmin),
		VMQueries:                prescompute.NewQueryHandler(vmQueries),
		AdminInstances:           prescompute.NewAdminHandler(adminQueries, adminDeletion),
		Publication:              prespublication.NewHandler(publications),
		PublicationRegistrations: prespublication.NewRegistrationHandler(registrations),
		OperationQueries: presprocessmanager.NewHandler(operations).
			WithRetry(operationRetry),
		ActionRequired: presactions.NewHandler(actions),
	})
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

// seedDevUsers creates fixed users for local development if they do not exist yet.
func seedDevUsers(ctx context.Context, users domain.Repository) error {
	seeds := []struct {
		id   domain.UserID
		role domain.Role
	}{
		{id: "dev-owner", role: domain.RoleOwner},
		{id: "dev-alice", role: domain.RoleBorrower},
		{id: "dev-bob", role: domain.RoleBorrower},
	}

	for _, seed := range seeds {
		_, err := users.FindByID(ctx, seed.id)
		if err == nil {
			continue
		}

		if !errors.Is(err, domain.ErrUserNotFound) {
			return fmt.Errorf("look up dev user %s: %w", seed.id, err)
		}

		user, err := domain.NewUser(seed.id, string(seed.id), seed.role)
		if err != nil {
			return fmt.Errorf("build dev user %s: %w", seed.id, err)
		}

		if seed.role == domain.RoleBorrower {
			user = user.WithPersonalInvitation()
		}

		err = users.Add(ctx, user)
		if err != nil {
			return fmt.Errorf("seed dev user %s: %w", seed.id, err)
		}
	}

	return nil
}

func requireDirectLoopback(next http.Handler) http.Handler {
	forwardedHeaders := []string{
		"Forwarded",
		"X-Forwarded-For",
		"X-Forwarded-Host",
		"X-Forwarded-Proto",
		"X-Real-IP",
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopback(r.RemoteAddr) || !isLoopback(r.Host) {
			http.NotFound(w, r)

			return
		}

		for _, name := range forwardedHeaders {
			if _, present := r.Header[textproto.CanonicalMIMEHeaderKey(name)]; present {
				http.NotFound(w, r)

				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func newManagementServices(
	client *ent.Client,
	audit *appaudit.Service,
) presidentity.ManagementServices {
	// GitHub App のインストール先は App の秘密鍵が要る（#59、#173）。つなぐまで 501 を返す。
	store := infraidentity.NewManagementStore(client)
	clock := infraidentity.SystemClock{}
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
			nil,
		),
	}
}
