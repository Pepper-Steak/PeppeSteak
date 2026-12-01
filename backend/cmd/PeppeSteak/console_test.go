package main

import (
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
)

const consoleIndex = "<!doctype html><div id=\"root\"></div>"

func testConsoleFiles() fstest.MapFS {
	return fstest.MapFS{"index.html": {Data: []byte(consoleIndex)}}
}

func TestConsoleServesIndexForClientRoutes(t *testing.T) {
	t.Parallel()

	client := newAPIClient(t)

	res := client.raw(http.MethodGet, "/console/vms", nil, nil)
	if res.status != http.StatusOK || string(res.body) != consoleIndex {
		t.Fatalf("status = %d, body = %q", res.status, res.body)
	}

	if got := res.header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("Content-Type = %q", got)
	}
}

func TestConsoleRedirectsToTrailingSlash(t *testing.T) {
	t.Parallel()

	client := newAPIClient(t)
	noRedirect := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	req, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		client.server.URL+"/console",
		http.NoBody,
	)
	if err != nil {
		t.Fatal(err)
	}

	res, err := noRedirect.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusTemporaryRedirect {
		t.Fatalf("status = %d, want 307", res.StatusCode)
	}

	if got := res.Header.Get("Location"); got != "/console/" {
		t.Errorf("Location = %q", got)
	}
}

func TestUnknownAPIPathIsNotHiddenByConsole(t *testing.T) {
	t.Parallel()

	client := newAPIClient(t)
	session := client.login("dev-alice")

	res := client.as(session, http.MethodGet, "/does-not-exist", nil)
	requireProblem(t, res, http.StatusNotFound, "route.not_found")

	anonymous := client.raw(http.MethodGet, "/api/v1/does-not-exist", nil, nil)
	if anonymous.status != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, want 401", anonymous.status)
	}
}
