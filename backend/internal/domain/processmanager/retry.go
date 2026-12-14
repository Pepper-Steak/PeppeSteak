package processmanager

import (
	"errors"
	"time"
)

// ErrNotRetryable means the operation is not stopped in a retryable state.
var ErrNotRetryable = errors.New("operation is not retryable")

// ErrInvalidRetryProgress means the saved progress has no usable resume point.
var ErrInvalidRetryProgress = errors.New("operation retry progress is invalid")

// RetryStep is the part of saved step progress needed to choose where to resume.
type RetryStep struct {
	Name   string
	Status Status
}

// RetryTransition changes the operation status and, if needed, the stopped step.
type RetryTransition struct {
	Status    Status
	StepIndex int
	UpdatedAt time.Time
}

// Retry resumes at the first unfinished step. A saved stopping reason, when present,
// must point to that step. An already confirmed step cannot be reset.
func (status Status) Retry(
	steps []RetryStep,
	stoppedStep string,
	now time.Time,
) (RetryTransition, error) {
	if status != Failed && status != WaitingForInput {
		return RetryTransition{}, ErrNotRetryable
	}

	for index, step := range steps {
		if step.Status == Succeeded {
			continue
		}

		if (step.Status == Pending || step.Status == Running || step.Status == Failed) &&
			step.Name != "" && (stoppedStep == "" || stoppedStep == step.Name) {
			return RetryTransition{Status: Pending, StepIndex: index, UpdatedAt: now}, nil
		}

		break
	}

	return RetryTransition{}, ErrInvalidRetryProgress
}

// LendingState is the lending state used to decide whether a step may run. It uses the API notation.
type LendingState string

// Lending states that decide whether a step may run.
const (
	LendingActive      LendingState = "active"
	LendingPaused      LendingState = "paused"
	LendingTerminating LendingState = "terminating"
	LendingTerminated  LendingState = "terminated"
)

// KindPauseLending is the operation that pauses a lending. It does not run while the lending is active.
const KindPauseLending = "pause_lending"

// LendingProgress is the lending state read with the operation before work is queued or started.
type LendingProgress struct {
	State     LendingState
	ExpiresAt time.Time
}

// CanRunStep checks the saved operation kind and the current lending state before a step.
// Cleanup steps can run even after expiry or termination.
func (l LendingProgress) CanRunStep(kind, step string, now time.Time) (bool, error) {
	switch l.State {
	case LendingActive, LendingPaused:
		if l.ExpiresAt.IsZero() {
			return false, ErrInvalidRetryProgress
		}

		if l.State == LendingActive {
			if kind == KindPauseLending {
				return false, nil
			}

			if now.Before(l.ExpiresAt) {
				return true, nil
			}
		}
	case LendingTerminating, LendingTerminated:
	default:
		return false, ErrInvalidRetryProgress
	}

	return isCleanupStep(step), nil
}

// isCleanupStep reports whether the step only stops or removes what the lending exposed.
func isCleanupStep(step string) bool {
	switch step {
	case "power_off", "remove_route", "delete_dns_record", "revoke_port", "remove_routes",
		"block_bastion", "power_off_instances", "delete_dns_records", "start_cooldown":
		return true
	default:
		return false
	}
}
