package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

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
	if !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("run error = %v, want address already in use", err)
	}
	if strings.Contains(logs.String(), "application started") {
		t.Fatalf("startup success was logged after listen failed: %s", logs.String())
	}
}
