package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"runtime/debug"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

func TestLoggerWritesJSONWithUTCVersionAndPart(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	newLogger(&output).LogAttrs(
		context.Background(),
		slog.LevelInfo,
		"application started",
		outcome.Success().Attr(),
	)

	var record map[string]any

	err := json.Unmarshal(output.Bytes(), &record)
	if err != nil {
		t.Fatalf("log is not valid JSON: %v", err)
	}

	if record["version"] == "" || record["part"] != logPart || record["result"] != "success" {
		t.Fatalf("log record lacks standard fields: %+v", record)
	}

	loggedAt, ok := record["time"].(string)
	if !ok {
		t.Fatalf("time field = %T (%v), want a UTC timestamp", record["time"], record["time"])
	}

	parsedAt, err := time.Parse(time.RFC3339Nano, loggedAt)
	if err != nil {
		t.Fatalf("time field %q is not RFC3339: %v", loggedAt, err)
	}

	_, offset := parsedAt.Zone()
	if offset != 0 {
		t.Fatalf("time zone offset = %d, want UTC", offset)
	}
}

func TestVersionFromBuildInfoUsesVCSRevision(t *testing.T) {
	t.Parallel()

	info := &debug.BuildInfo{
		Main: debug.Module{Version: "(devel)"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "0123456789abcdef"},
			{Key: "vcs.modified", Value: "true"},
		},
	}
	if got, want := versionFromBuildInfo(info), "0123456789abcdef-modified"; got != want {
		t.Fatalf("versionFromBuildInfo() = %q, want %q", got, want)
	}
}

func TestVersionFromBuildInfoKeepsReleaseVersionAndRevision(t *testing.T) {
	t.Parallel()

	info := &debug.BuildInfo{
		Main: debug.Module{Version: "v1.2.3"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "abcdef012345"},
		},
	}
	if got, want := versionFromBuildInfo(info), "v1.2.3+abcdef012345"; got != want {
		t.Fatalf("versionFromBuildInfo() = %q, want %q", got, want)
	}
}
