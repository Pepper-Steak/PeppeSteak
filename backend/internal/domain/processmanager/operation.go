// Package processmanager defines the state and public failure rules of an Operation.
package processmanager

import "strings"

// Status is the persisted state of an Operation.
type Status string

// Operation states as defined by the API contract.
const (
	Pending         Status = "pending"
	Running         Status = "running"
	Succeeded       Status = "succeeded"
	Failed          Status = "failed"
	WaitingForInput Status = "waiting_for_input"
	Canceled        Status = "canceled"
)

// Kind is the operation kind published by the API contract.
type Kind string

// Operation kinds as defined by the API contract.
const (
	CreateEndpoint   Kind = "create_endpoint"
	DeleteEndpoint   Kind = "delete_endpoint"
	CreateInstance   Kind = "create_instance"
	StartInstance    Kind = "start_instance"
	StopInstance     Kind = "stop_instance"
	DeleteInstance   Kind = "delete_instance"
	PauseLending     Kind = "pause_lending"
	ResumeLending    Kind = "resume_lending"
	TerminateLending Kind = "terminate_lending"
)

// Valid reports whether the kind is part of the Operation contract.
func (kind Kind) Valid() bool {
	switch kind {
	case CreateEndpoint, DeleteEndpoint, CreateInstance, StartInstance, StopInstance,
		DeleteInstance, PauseLending, ResumeLending, TerminateLending:
		return true
	default:
		return false
	}
}

// Valid reports whether a saved status is part of the Operation contract.
func (status Status) Valid() bool {
	return status == Pending || status == Running || status == Succeeded || status.AllowsFailure()
}

// AllowsFailure limits published stopping reasons to stopped operations.
func (status Status) AllowsFailure() bool {
	return status == Failed || status == WaitingForInput || status == Canceled
}

// ValidFailureCode accepts a namespaced problem code, keeping external error text out of the API.
func ValidFailureCode(code string) bool {
	if !strings.Contains(code, ".") {
		return false
	}

	for part := range strings.SplitSeq(code, ".") {
		if part == "" || part[0] < 'a' || part[0] > 'z' ||
			strings.ContainsFunc(part, invalidCodeCharacter) {
			return false
		}
	}

	return true
}

func invalidCodeCharacter(character rune) bool {
	return (character < 'a' || character > 'z') && (character < '0' || character > '9') &&
		character != '_'
}
