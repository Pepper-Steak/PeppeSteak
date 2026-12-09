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

// LendingProgress is the lending state read with the operation before work is queued or started.
type LendingProgress struct {
	State     string
	ExpiresAt time.Time
}

// CanRunStep is checked again against current lending data before every Worker step.
// Known cleanup steps can run even after expiry or termination.
func (l LendingProgress) CanRunStep(step string, now time.Time) (bool, error) {
	switch l.State {
	case "active", "paused":
		if l.ExpiresAt.IsZero() {
			return false, ErrInvalidRetryProgress
		}

		if l.State == "active" && now.Before(l.ExpiresAt) {
			return true, nil
		}
	case "terminating", "terminated":
	default:
		return false, ErrInvalidRetryProgress
	}

	switch step {
	case "restore_power", "restore_routes", "allow_bastion":
		return l.State == "paused" && now.Before(l.ExpiresAt), nil
	case "power_off", "remove_route", "delete_dns_record", "revoke_port", "remove_routes",
		"block_bastion", "power_off_instances", "delete_dns_records", "start_cooldown":
		return true, nil
	default:
		return false, nil
	}
}
