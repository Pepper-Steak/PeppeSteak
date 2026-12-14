package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 30 * time.Second
	maxHeaderBytes    = 16 << 10
	shutdownTimeout   = 10 * time.Second
)

// serve listens on cfg.listen until ctx is canceled and records the lifecycle in the audit log.
func serve(
	ctx context.Context,
	cfg config,
	handler http.Handler,
	auditLogger appaudit.Logger,
	logger *slog.Logger,
) error {
	server := newHTTPServer(cfg, handler, logger)

	listener, err := new(net.ListenConfig).Listen(ctx, "tcp", cfg.listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close() //nolint:errcheck // server shutdown closes the listener; nothing useful to do on failure

	serveErr := make(chan error, 1)

	go func() {
		serveErr <- server.Serve(listener)
	}()

	recordLifecycleAudit(ctx, auditLogger, logger, "application.started", outcome.Success(), "")
	logger.Info(
		"application started",
		slog.String("request_id", ""),
		slog.String("user_id", ""),
		slog.String("source_ip", ""),
		outcome.Success().Attr(),
		slog.String("addr", cfg.listen),
		slog.Bool("devAuth", cfg.devAuth),
	)

	select {
	case serveFailure := <-serveErr:
		recordLifecycleAudit(
			context.WithoutCancel(ctx),
			auditLogger,
			logger,
			"application.stopped",
			outcome.Error(),
			"serve.failed",
		)

		return fmt.Errorf("serve: %w", serveFailure)
	case <-ctx.Done():
	}

	return shutdown(ctx, server, auditLogger, logger)
}

// shutdown waits up to shutdownTimeout for in-flight requests and records the stop.
func shutdown(
	ctx context.Context,
	server *http.Server,
	auditLogger appaudit.Logger,
	logger *slog.Logger,
) error {
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	err := server.Shutdown(shutdownCtx)
	if err != nil {
		recordLifecycleAudit(
			shutdownCtx,
			auditLogger,
			logger,
			"application.stopped",
			outcome.Error(),
			"shutdown.failed",
		)

		return fmt.Errorf("shutdown: %w", err)
	}

	recordLifecycleAudit(
		shutdownCtx,
		auditLogger,
		logger,
		"application.stopped",
		outcome.Success(),
		"",
	)
	logger.Info(
		"application stopped",
		slog.String("request_id", ""),
		slog.String("user_id", ""),
		slog.String("source_ip", ""),
		outcome.Success().Attr(),
	)

	return nil
}

// newHTTPServer sends the server's own errors (TLS handshakes, broken connections) to the
// structured log instead of the standard logger.
func newHTTPServer(cfg config, handler http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Addr:              cfg.listen,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
}
