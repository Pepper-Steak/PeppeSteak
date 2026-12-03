package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
)

const defaultTrustedProxyCIDRs = "127.0.0.1/32,::1/128"

// errListenNotLoopback prevents exposing the plain HTTP API without its local TLS proxy.
var errListenNotLoopback = errors.New(
	"-listen must be a loopback IP address; terminate external TLS at Caddy",
)

// errDevAuthNotLocal prevents enabling the user-selectable development login for public origins.
var errDevAuthNotLocal = errors.New(
	"-dev-auth lets anyone log in as any user, so -allowed-origin must be a loopback origin",
)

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

// validate rejects settings that would expose the API or the development login beyond loopback.
func (cfg config) validate() error {
	if !isLoopback(cfg.listen) {
		return errListenNotLoopback
	}

	if cfg.devAuth && !isLoopbackOrigin(cfg.allowedOrigin) {
		return errDevAuthNotLocal
	}

	return nil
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
