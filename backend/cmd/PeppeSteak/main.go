// Command PeppeSteak wires the API and worker dependencies.
//
// The files in this package are split by role:
//   - main.go: process entry point and startup order
//   - config.go: flags and their validation
//   - wire.go: dependency wiring of the HTTP handler
//   - server.go: HTTP server lifecycle
//   - lifecycle.go: audit records of start and stop
//   - logger.go: structured logger
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

func main() {
	logger := newLogger(os.Stdout)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	err := run(ctx, os.Args[1:], logger)

	stop()

	if err != nil {
		logger.Error(
			"application exit",
			slog.String("request_id", ""),
			slog.String("user_id", ""),
			slog.String("source_ip", ""),
			outcome.Error().Attr(),
			slog.Any("error", err),
		)
		os.Exit(1)
	}
}

// run reads the configuration, opens the database, wires the handler and serves until ctx ends.
func run(ctx context.Context, args []string, logger *slog.Logger) error {
	cfg, err := parseConfig(args)
	if err != nil {
		return err
	}

	err = cfg.validate()
	if err != nil {
		return err
	}

	db, err := database.Open(ctx, cfg.databasePath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close() //nolint:errcheck // closing at exit; nothing useful to do on failure

	handler, auditLogger, err := newHandler(ctx, cfg, db, logger)
	if err != nil {
		return err
	}

	return serve(ctx, cfg, handler, auditLogger, logger)
}
