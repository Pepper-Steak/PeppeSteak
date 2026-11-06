// Command PeppeSteak wires the API and worker dependencies.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

// errDevAuthNotLoopback is returned when the development login would be reachable from other machines.
var errDevAuthNotLoopback = errors.New(
	"-dev-auth lets anyone log in as any user, so -listen must be a loopback address",
)

const (
	readHeaderTimeout        = 10 * time.Second
	readTimeout              = 30 * time.Second
	shutdownTimeout          = 10 * time.Second
	lifecycleAuditTimeout    = 2 * time.Second
	defaultTrustedProxyCIDRs = "127.0.0.1/32,::1/128"
)

// main starts the process; all wiring lives in run and newHandler.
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
			slog.String("result", "error"),
			slog.Any("error", err),
		)
		os.Exit(1)
	}
}

// config is read once at startup. Nothing below this point reads flags or the environment.
type config struct {
	listen         string
	databasePath   string
	trustedProxies []netip.Prefix
	allowedOrigin  string
	devAuth        bool
}

func parseConfig(args []string) (config, error) {
	var cfg config
	var trustedProxyCIDRs string

	flags := flag.NewFlagSet("PeppeSteak", flag.ContinueOnError)
	flags.StringVar(&cfg.listen, "listen", "127.0.0.1:8080", "address of the management API")
	flags.StringVar(&cfg.databasePath, "db", "data/peppesteak.db", "path of the SQLite database")
	flags.StringVar(
		&trustedProxyCIDRs,
		"trusted-proxies",
		defaultTrustedProxyCIDRs,
		"comma-separated CIDRs allowed to set X-Forwarded-For",
	)
	flags.StringVar(
		&cfg.allowedOrigin,
		"allowed-origin",
		"https://iaas.tukushityann.net",
		"exact Origin of the management UI",
	)
	flags.BoolVar(
		&cfg.devAuth,
		"dev-auth",
		false,
		"enable the development login and seed users (loopback only)",
	)

	err := flags.Parse(args)
	if err != nil {
		return config{}, fmt.Errorf("parse flags: %w", err)
	}
	cfg.trustedProxies, err = parseTrustedProxies(trustedProxyCIDRs)
	if err != nil {
		return config{}, err
	}

	return cfg, nil
}

func parseTrustedProxies(cidrList string) ([]netip.Prefix, error) {
	if strings.TrimSpace(cidrList) == "" {
		return nil, nil
	}

	var prefixes []netip.Prefix
	for _, cidr := range strings.Split(cidrList, ",") {
		prefix, err := netip.ParsePrefix(strings.TrimSpace(cidr))
		if err != nil {
			return nil, fmt.Errorf("parse trusted proxy CIDR %q: %w", cidr, err)
		}
		prefixes = append(prefixes, prefix.Masked())
	}

	return prefixes, nil
}

func run(ctx context.Context, args []string, logger *slog.Logger) error {
	cfg, err := parseConfig(args)
	if err != nil {
		return err
	}

	if cfg.devAuth && !isLoopback(cfg.listen) {
		return errDevAuthNotLoopback
	}

	db, err := database.Open(ctx, cfg.databasePath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close() //nolint:errcheck // closing at exit; nothing useful to do on failure

	handler, auditRecorder, err := newHandler(ctx, cfg, db, logger)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              cfg.listen,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
	}
	listener, err := net.Listen("tcp", cfg.listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close() //nolint:errcheck // server shutdown closes the listener; nothing useful to do on failure

	serveErr := make(chan error, 1)

	go func() {
		serveErr <- server.Serve(listener)
	}()

	recordLifecycleAudit(ctx, auditRecorder, logger, "application.started", "success", "")
	logger.Info(
		"application started",
		slog.String("request_id", ""),
		slog.String("user_id", ""),
		slog.String("source_ip", ""),
		slog.String("result", "success"),
		slog.String("addr", cfg.listen),
		slog.Bool("devAuth", cfg.devAuth),
	)

	select {
	case serveFailure := <-serveErr:
		recordLifecycleAudit(
			context.WithoutCancel(ctx),
			auditRecorder,
			logger,
			"application.stopped",
			"error",
			"serve.failed",
		)
		return fmt.Errorf("serve: %w", serveFailure)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	err = server.Shutdown(shutdownCtx)
	if err != nil {
		recordLifecycleAudit(
			shutdownCtx,
			auditRecorder,
			logger,
			"application.stopped",
			"error",
			"shutdown.failed",
		)
		return fmt.Errorf("shutdown: %w", err)
	}
	recordLifecycleAudit(shutdownCtx, auditRecorder, logger, "application.stopped", "success", "")
	logger.Info(
		"application stopped",
		slog.String("request_id", ""),
		slog.String("user_id", ""),
		slog.String("source_ip", ""),
		slog.String("result", "success"),
	)

	return nil
}

func recordLifecycleAudit(
	ctx context.Context,
	recorder appidentity.AuditRecorder,
	logger *slog.Logger,
	action, result, reason string,
) {
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), lifecycleAuditTimeout)
	defer cancel()

	if reason == "" {
		reason = "normal"
	}
	requestID, err := newLifecycleRequestID()
	if err != nil {
		logger.Error(
			"generate application lifecycle request ID",
			slog.String("action", action),
			slog.Any("error", err),
		)

		return
	}
	event := appidentity.AuditEvent{
		OccurredAt: time.Now().UTC(),
		RequestID:  requestID,
		ActorID:    "system",
		Action:     action,
		Target:     "PeppeSteak",
		Result:     result,
		Reason:     reason,
	}
	err = recorder.Record(auditCtx, event)
	attributes := []slog.Attr{
		slog.String("request_id", event.RequestID),
		slog.String("user_id", "system"),
		slog.String("source_ip", ""),
		slog.String("action", event.Action),
		slog.String("target", event.Target),
		slog.String("result", event.Result),
		slog.String("reason", event.Reason),
	}
	if err != nil {
		attributes = append(attributes, slog.Any("error", err))
		logger.LogAttrs(auditCtx, slog.LevelError, "application lifecycle audit failed", attributes...)

		return
	}
	logger.LogAttrs(auditCtx, slog.LevelInfo, "application lifecycle audit recorded", attributes...)
}

func newLifecycleRequestID() (string, error) {
	var value [16]byte
	_, err := rand.Read(value[:])
	if err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}

	return hex.EncodeToString(value[:]), nil
}

func isLoopback(listen string) bool {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return false
	}

	if host == "localhost" {
		return true
	}

	addr, err := netip.ParseAddr(host)

	return err == nil && addr.IsLoopback()
}
