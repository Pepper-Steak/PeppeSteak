package outcome_test

import (
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
)

var errUnexpected = errors.New("unexpected failure")

func TestResultValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		result outcome.Result
		text   string
		level  slog.Level
	}{
		{"success", outcome.Success(), "success", slog.LevelInfo},
		{"rejected", outcome.Rejected(), "rejected", slog.LevelWarn},
		{"denied", outcome.Denied(), "denied", slog.LevelWarn},
		{"error", outcome.Error(), "error", slog.LevelError},
		{"zero value is error", outcome.Result{}, "error", slog.LevelError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if test.result.String() != test.text {
				t.Fatalf("String() = %q, want %q", test.result.String(), test.text)
			}

			if test.result.Level() != test.level {
				t.Fatalf("Level() = %v, want %v", test.result.Level(), test.level)
			}

			attr := test.result.Attr()
			if attr.Key != "result" || attr.Value.String() != test.text {
				t.Fatalf("Attr() = %v, want result=%s", attr, test.text)
			}
		})
	}
}

func TestFromKind(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind apperror.Kind
		want outcome.Result
	}{
		{apperror.KindInvalid, outcome.Rejected()},
		{apperror.KindNotFound, outcome.Rejected()},
		{apperror.KindConflict, outcome.Rejected()},
		{apperror.KindGone, outcome.Rejected()},
		{apperror.KindUnauthenticated, outcome.Denied()},
		{apperror.KindForbidden, outcome.Denied()},
		{apperror.KindUnavailable, outcome.Error()},
		{apperror.KindServiceUnavailable, outcome.Error()},
		{apperror.Kind(0), outcome.Error()},
		{apperror.Kind(999), outcome.Error()},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("kind %d", test.kind), func(t *testing.T) {
			t.Parallel()

			if got := outcome.FromKind(test.kind); got != test.want {
				t.Fatalf("FromKind(%d) = %v, want %v", test.kind, got, test.want)
			}
		})
	}
}

func TestFromError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want outcome.Result
	}{
		{"nil", nil, outcome.Success()},
		{"rejected", apperror.NotFound("x.not_found"), outcome.Rejected()},
		{"denied", apperror.Unauthenticated(), outcome.Denied()},
		{
			"wrapped",
			fmt.Errorf("wrap: %w", apperror.New(apperror.KindForbidden, "x", "m")),
			outcome.Denied(),
		},
		{"unavailable", apperror.New(apperror.KindUnavailable, "x", "m"), outcome.Error()},
		{"plain error", errUnexpected, outcome.Error()},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := outcome.FromError(test.err); got != test.want {
				t.Fatalf("FromError() = %v, want %v", got, test.want)
			}
		})
	}
}
