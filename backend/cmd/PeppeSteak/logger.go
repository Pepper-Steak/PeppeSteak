package main

import (
	"io"
	"log/slog"
	"runtime/debug"
)

const (
	logPart            = "management-api"
	developmentVersion = "development"
)

func newLogger(output io.Writer) *slog.Logger {
	options := &slog.HandlerOptions{
		AddSource: false,
		Level:     nil,
		ReplaceAttr: func(_ []string, attribute slog.Attr) slog.Attr {
			if attribute.Key == slog.TimeKey && attribute.Value.Kind() == slog.KindTime {
				attribute.Value = slog.TimeValue(attribute.Value.Time().UTC())
			}

			return attribute
		},
	}

	return slog.New(slog.NewJSONHandler(output, options)).With(
		slog.String("version", buildVersion()),
		slog.String("part", logPart),
	)
}

func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return developmentVersion
	}

	return versionFromBuildInfo(info)
}

func versionFromBuildInfo(info *debug.BuildInfo) string {
	if info == nil {
		return developmentVersion
	}

	version := info.Main.Version
	if version == "(devel)" {
		version = ""
	}

	revision := ""
	modified := false

	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		default:
		}
	}

	if revision != "" {
		if version == "" {
			version = revision
		} else {
			version += "+" + revision
		}
	}

	if version == "" {
		version = developmentVersion
	}

	if modified {
		version += "-modified"
	}

	return version
}
