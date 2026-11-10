package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appidentity "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
)

var errAuditDatabaseUnavailable = errors.New("audit database unavailable")

func TestParseTrustedProxyConfiguration(t *testing.T) {
	t.Parallel()

	config, err := parseConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(config.trustedProxies) != 2 ||
		config.trustedProxies[0] != netip.MustParsePrefix("127.0.0.1/32") ||
		config.trustedProxies[1] != netip.MustParsePrefix("::1/128") {
		t.Fatalf("default trusted proxies = %v", config.trustedProxies)
	}

	config, err = parseConfig([]string{"-trusted-proxies", "192.0.2.0/24, 2001:db8::/32"})
	if err != nil {
		t.Fatal(err)
	}
	if len(config.trustedProxies) != 2 ||
		config.trustedProxies[0] != netip.MustParsePrefix("192.0.2.0/24") ||
		config.trustedProxies[1] != netip.MustParsePrefix("2001:db8::/32") {
		t.Fatalf("configured trusted proxies = %v", config.trustedProxies)
	}

	_, err = parseConfig([]string{"-trusted-proxies", "not-a-cidr"})
	if err == nil {
		t.Fatal("invalid trusted proxy CIDR was accepted")
	}
}

func TestRunDoesNotLogStartedWhenListenFails(t *testing.T) {
	t.Parallel()

	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close() //nolint:errcheck // held through run to force the bind failure

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	err = run(context.Background(), []string{
		"-listen", occupied.Addr().String(),
		"-db", filepath.Join(t.TempDir(), "startup.db"),
	}, logger)
	var listenError *net.OpError
	if !errors.As(err, &listenError) || listenError.Op != "listen" {
		t.Fatalf("run error = %v, want a listen error", err)
	}
	if strings.Contains(logs.String(), "application started") {
		t.Fatalf("startup success was logged after listen failed: %s", logs.String())
	}
}

type auditRecorderStub struct {
	events []appidentity.AuditEvent
	err    error
}

func (r *auditRecorderStub) Record(_ context.Context, event appidentity.AuditEvent) error {
	r.events = append(r.events, event)

	return r.err
}

func TestRunPersistsStartupAndShutdownAuditEvents(t *testing.T) {
	t.Parallel()

	reserved, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := reserved.Addr().String()
	if err = reserved.Close(); err != nil {
		t.Fatal(err)
	}

	databasePath := filepath.Join(t.TempDir(), "lifecycle.db")
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, []string{
			"-listen", address,
			"-db", databasePath,
			"-dev-auth",
		}, logger)
	}()
	runCompleted := false
	t.Cleanup(func() {
		if !runCompleted {
			cancel()
			<-done
		}
	})

	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(10 * time.Second)
	ready := false
	for time.Now().Before(deadline) {
		request, requestErr := http.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			"http://"+address+"/api/v1/ssh-keys",
			nil,
		)
		if requestErr != nil {
			t.Fatal(requestErr)
		}
		response, requestErr := client.Do(request)
		if requestErr == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusUnauthorized {
				ready = true
				break
			}
		}
		select {
		case runErr := <-done:
			runCompleted = true
			t.Fatalf("run exited before becoming ready: %v", runErr)
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ready {
		cancel()
		runErr := <-done
		runCompleted = true
		t.Fatalf("server did not become ready; run error = %v", runErr)
	}

	cancel()
	if err = <-done; err != nil {
		runCompleted = true
		t.Fatalf("run = %v, want clean shutdown", err)
	}
	runCompleted = true

	db, err := database.Open(context.Background(), databasePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	rows, err := db.QueryContext(context.Background(), `
		SELECT request_id, action, actor_id, target, result
		FROM identity_audit_records
		WHERE action IN ('application.started', 'application.stopped')
		ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		closeErr := rows.Close()
		if closeErr != nil {
			t.Errorf("close lifecycle audit rows: %v", closeErr)
		}
	}()
	var events []appidentity.AuditEvent
	for rows.Next() {
		var event appidentity.AuditEvent
		scanErr := rows.Scan(
			&event.RequestID,
			&event.Action,
			&event.ActorID,
			&event.Target,
			&event.Result,
		)
		if scanErr != nil {
			t.Fatal(scanErr)
		}
		events = append(events, event)
	}
	rowsErr := rows.Err()
	if rowsErr != nil {
		t.Fatal(rowsErr)
	}
	if len(events) != 2 {
		t.Fatalf(
			"lifecycle audit events = %+v, want startup and shutdown; logs = %s",
			events,
			logs.String(),
		)
	}
	for i, action := range []string{"application.started", "application.stopped"} {
		event := events[i]
		if event.RequestID == "" || event.Action != action || event.ActorID != "system" ||
			event.Target != "PeppeSteak" || event.Result != "success" {
			t.Fatalf("lifecycle event = %+v, want action %q and system success", event, action)
		}
		if !strings.Contains(logs.String(), `"action":"`+action+`"`) ||
			!strings.Contains(logs.String(), `"request_id":"`+event.RequestID+`"`) {
			t.Fatalf(
				"application log is missing audit action %q and request ID %q: %s",
				action,
				event.RequestID,
				logs.String(),
			)
		}
	}
}

func TestShutdownTimeoutStillPersistsFailureAuditEvent(t *testing.T) {
	t.Parallel()

	databasePath := filepath.Join(t.TempDir(), "shutdown-timeout.db")
	db, err := database.Open(context.Background(), databasePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	_, auditRecorder, err := newHandler(
		context.Background(),
		config{allowedOrigin: testOrigin},
		db,
		slog.New(slog.DiscardHandler),
	)
	if err != nil {
		t.Fatal(err)
	}

	handlerStarted := make(chan struct{})
	releaseHandler := make(chan struct{})
	server := &http.Server{
		Handler: http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			close(handlerStarted)
			select {
			case <-releaseHandler:
			case <-request.Context().Done():
				return
			}
			writer.WriteHeader(http.StatusNoContent)
		}),
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	serveDone := make(chan error, 1)
	go func() { serveDone <- server.Serve(listener) }()
	t.Cleanup(func() {
		close(releaseHandler)
		_ = server.Close()
		<-serveDone
	})

	requestDone := make(chan error, 1)
	go func() {
		client := &http.Client{Timeout: 5 * time.Second}
		request, requestErr := http.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			"http://"+listener.Addr().String(),
			http.NoBody,
		)
		if requestErr != nil {
			requestDone <- requestErr

			return
		}

		response, requestErr := client.Do(request)
		if response != nil {
			_ = response.Body.Close()
		}
		requestDone <- requestErr
	}()
	select {
	case <-handlerStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not reach the blocking handler")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err = server.Shutdown(shutdownCtx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("shutdown error = %v, want deadline exceeded", err)
	}

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	recordLifecycleAudit(
		shutdownCtx,
		auditRecorder,
		logger,
		"application.stopped",
		"error",
		"shutdown.failed",
	)

	var requestID, result, reason string
	err = db.QueryRowContext(context.Background(), `
		SELECT request_id, result, reason
		FROM identity_audit_records
		WHERE action = 'application.stopped'
		ORDER BY id DESC
		LIMIT 1`).Scan(&requestID, &result, &reason)
	if err != nil {
		t.Fatalf("query shutdown audit after timed-out context: %v; logs = %s", err, logs.String())
	}
	if requestID == "" || result != "error" || reason != "shutdown.failed" {
		t.Fatalf("shutdown audit = requestID %q, result %q, reason %q", requestID, result, reason)
	}
	select {
	case requestErr := <-requestDone:
		if requestErr != nil {
			t.Fatalf("request to blocking handler: %v", requestErr)
		}
	default:
	}
}

func TestLifecycleAuditFailureIsLoggedAndDoesNotStopCaller(t *testing.T) {
	t.Parallel()

	recorder := &auditRecorderStub{err: errAuditDatabaseUnavailable}
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	recordLifecycleAudit(
		context.Background(),
		appidentity.NewAuditService(recorder, logger),
		logger,
		"application.started",
		"success",
		"",
	)
	if len(recorder.events) != 1 {
		t.Fatalf("audit calls = %d, want 1", len(recorder.events))
	}
	if recorder.events[0].OccurredAt.IsZero() ||
		recorder.events[0].OccurredAt.Location() != time.UTC {
		t.Fatalf("audit time = %v, want a UTC timestamp", recorder.events[0].OccurredAt)
	}
	if !strings.Contains(logs.String(), "persist audit record") ||
		!strings.Contains(logs.String(), "audit database unavailable") {
		t.Fatalf("audit failure was not logged: %s", logs.String())
	}
}
