package publication

import (
	"errors"
	"time"
)

// EndpointID identifies one published service.
type EndpointID string

// EndpointPartState is the independently recorded state of DNS, route or TLS.
type EndpointPartState string

// States of each external part.
const (
	Pending EndpointPartState = "pending"
	Ready   EndpointPartState = "ready"
	Failed  EndpointPartState = "failed"
)

// Endpoint errors distinguish malformed data from conflicting operations.
var (
	ErrInvalidEndpoint = errors.New("publication: invalid endpoint")
	ErrEndpointBusy    = errors.New("publication: endpoint already has an active operation")
)

// EndpointSnapshot holds persisted configuration and observed state. A zero time
// means no observation has been recorded. An empty operation ID means no active operation.
type EndpointSnapshot struct {
	ID                     EndpointID
	PublicName, InstanceID string
	Port                   int
	DNS, Route, TLS        EndpointPartState
	ObservedAt             time.Time
	ActiveOperationID      string
}

// Endpoint represents an existing published service.
type Endpoint struct {
	state EndpointSnapshot
}

// RestoreEndpoint reconstructs an endpoint without inferring any readiness.
// Persisted parts that have not been confirmed are represented as Pending.
func RestoreEndpoint(state *EndpointSnapshot) (Endpoint, error) {
	if state.ID == "" || !validLabel(state.PublicName) || state.InstanceID == "" ||
		state.Port < 1 ||
		state.Port > 65535 {
		return Endpoint{}, ErrInvalidEndpoint
	}

	if !state.DNS.valid() || !state.Route.valid() || !state.TLS.valid() {
		return Endpoint{}, ErrInvalidEndpoint
	}

	return Endpoint{state: *state}, nil
}

// Snapshot returns a copy of the recorded states. A service is available when
// all three parts are Ready.
func (endpoint *Endpoint) Snapshot() EndpointSnapshot {
	return endpoint.state
}

// ID は公開サービスの ID を返す。
func (endpoint *Endpoint) ID() EndpointID { return endpoint.state.ID }

// PublicName は公開に使っている名前を返す。
func (endpoint *Endpoint) PublicName() string { return endpoint.state.PublicName }

// RequestRemoval records the operation without changing any external observations.
func (endpoint *Endpoint) RequestRemoval(operationID string) error {
	if endpoint.state.ID == "" || operationID == "" {
		return ErrInvalidEndpoint
	}

	if endpoint.state.ActiveOperationID != "" {
		return ErrEndpointBusy
	}

	endpoint.state.ActiveOperationID = operationID

	return nil
}

func (state EndpointPartState) valid() bool {
	return state == Pending || state == Ready || state == Failed
}
