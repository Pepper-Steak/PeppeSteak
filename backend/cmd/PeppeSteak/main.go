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
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

// errListenNotLoopback prevents exposing the plain HTTP API without its local TLS proxy.
var errListenNotLoopback = errors.New(
	"-listen must be a loopback IP address; terminate external TLS at Caddy",
)

// errDevAuthNotLocal prevents enabling the user-selectable development login for public origins.
var errDevAuthNotLocal = errors.New(
	"-dev-auth lets anyone log in as any user, so -allowed-origin must be a loopback origin",
)

const (
	readHeaderTimeout        = 10 * time.Second
	readTimeout              = 30 * time.Second
	writeTimeout             = 30 * time.Second
	maxHeaderBytes           = 16 << 10
	shutdownTimeout          = 10 * time.Second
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
	var (
		cfg               config
		trustedProxyCIDRs string
	)

	flags := flag.NewFlagSet("PeppeSteak", flag.ContinueOnError)
	flags.StringVar(
		&cfg.listen,
		"listen",
		"127.0.0.1:8080",
		"loopback address of the management API behind the local TLS proxy",
	)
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

	for cidr := range strings.SplitSeq(cidrList, ",") {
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

	if !isLoopback(cfg.listen) {
		return errListenNotLoopback
	}

	if cfg.devAuth && !isLoopbackOrigin(cfg.allowedOrigin) {
		return errDevAuthNotLocal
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

// serve listens on cfg.listen until ctx is canceled and records the lifecycle in the audit log.
func serve(
	ctx context.Context,
	cfg config,
	handler http.Handler,
	auditLogger appidentity.AuditLogger,
	logger *slog.Logger,
) error {
	server := newHTTPServer(cfg, handler)

	listener, err := new(net.ListenConfig).Listen(ctx, "tcp", cfg.listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close() //nolint:errcheck // server shutdown closes the listener; nothing useful to do on failure

	serveErr := make(chan error, 1)

	go func() {
		serveErr <- server.Serve(listener)
	}()

	recordLifecycleAudit(ctx, auditLogger, logger, "application.started", "success", "")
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
			auditLogger,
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
			auditLogger,
			logger,
			"application.stopped",
			"error",
			"shutdown.failed",
		)

		return fmt.Errorf("shutdown: %w", err)
	}

	recordLifecycleAudit(shutdownCtx, auditLogger, logger, "application.stopped", "success", "")
	logger.Info(
		"application stopped",
		slog.String("request_id", ""),
		slog.String("user_id", ""),
		slog.String("source_ip", ""),
		slog.String("result", "success"),
	)

	return nil
}

func newHTTPServer(cfg config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              cfg.listen,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}
}

func recordLifecycleAudit(
	ctx context.Context,
	auditLogger appidentity.AuditLogger,
	logger *slog.Logger,
	action, result, reason string,
) {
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
		SourceIP:   "",
		Method:     "",
		Action:     action,
		Target:     "PeppeSteak",
		Result:     result,
		Reason:     reason,
	}
	if auditLogger != nil {
		auditLogger.Record(ctx, &event)
	}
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

	addr, err := netip.ParseAddr(host)

	return err == nil && addr.Unmap().IsLoopback()
}

func isLoopbackOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.Opaque != "" ||
		parsed.User != nil ||
		parsed.Path != "" ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return false
	}

	addr, err := netip.ParseAddr(parsed.Hostname())

	return err == nil && addr.Unmap().IsLoopback()
}
