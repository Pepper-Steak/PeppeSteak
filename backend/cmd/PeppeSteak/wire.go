package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	infraidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/httpapi"
	presidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/presentation/identity"
)

// newHandler is the composition root: it migrates the database, builds each layer from the
// inside out (repository → use cases → HTTP handlers) and returns the root handler.
func newHandler(
	ctx context.Context,
	cfg config,
	db *sql.DB,
	logger *slog.Logger,
) (http.Handler, appidentity.AuditRecorder, error) {
	migrations, err := infraidentity.Migrations()
	if err != nil {
		return nil, nil, fmt.Errorf("load identity migrations: %w", err)
	}

	err = database.Migrate(ctx, db, infraidentity.MigrationScope, migrations)
	if err != nil {
		return nil, nil, fmt.Errorf("migrate identity: %w", err)
	}

	client := infraidentity.NewClient(db)
	users := infraidentity.NewRepository(client)
	auditRecorder := infraidentity.NewAuditRecorder(client)
	identityService := appidentity.NewService(
		users,
		infraidentity.SSHKeyParser{},
		infraidentity.SystemClock{},
		infraidentity.RandomIDs{},
		auditRecorder,
		logger,
	)

	// Until the IdP is chosen (Q-01), only the development login can authenticate.
	sessions := infraidentity.NewDevSessions(users, httpapi.SessionCookieName, cfg.allowedOrigin)

	root := http.NewServeMux()
	root.Handle("/api/v1/", httpapi.NewHandler(httpapi.Config{
		Server:         httpapi.NewServer(presidentity.NewHandler(identityService)),
		Authenticator:  sessions,
		AuditRecorder:  auditRecorder,
		TrustedProxies: cfg.trustedProxies,
		AllowedOrigin:  cfg.allowedOrigin,
		Logger:         logger,
	}))

	if cfg.devAuth {
		err := seedDevUsers(ctx, users)
		if err != nil {
			return nil, nil, err
		}

		root.Handle("/dev/", sessions.LoginHandler())
	}

	return root, auditRecorder, nil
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

		err = users.Add(ctx, user)
		if err != nil {
			return fmt.Errorf("seed dev user %s: %w", seed.id, err)
		}
	}

	return nil
}
