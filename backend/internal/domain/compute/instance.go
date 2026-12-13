package compute

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// VM mutation kinds used by the application and worker.
const (
	Create = "create_instance"
	Start  = "start_instance"
	Stop   = "stop_instance"
	Delete = "delete_instance"
	Lookup = "update_key_lookup"
)

// Lifecycle は VM の作成から削除までの段階。API と保存で同じ表記を使う。
type Lifecycle string

// VM の段階。
const (
	LifecycleCreating          Lifecycle = "creating"
	LifecycleAwaitingFirstBoot Lifecycle = "awaiting_first_boot"
	LifecycleReady             Lifecycle = "ready"
	LifecycleDeleting          Lifecycle = "deleting"
)

// PowerState は VM の電源の状態。希望する状態と、Worker が観測した状態の両方に使う。
type PowerState string

// 電源の状態。PowerUnknown は観測した状態だけに使う。
const (
	PowerRunning PowerState = "running"
	PowerStopped PowerState = "stopped"
	PowerUnknown PowerState = "unknown"
)

// Connectable は利用者に接続先の IP を見せられる段階かを返す。予約しただけの IP は見せない。
func (l Lifecycle) Connectable() bool {
	return l == LifecycleAwaitingFirstBoot || l == LifecycleReady
}

// desirable は希望する電源の状態として取りうる値かを返す。
func (p PowerState) desirable() bool { return p == PowerRunning || p == PowerStopped }

// valid は観測した電源の状態として取りうる値かを返す。
func (p PowerState) valid() bool { return p.desirable() || p == PowerUnknown }

// manageable は借り手が設定や電源、削除を依頼できる段階かを返す。
func (l Lifecycle) manageable() bool {
	return l == LifecycleCreating || l == LifecycleAwaitingFirstBoot || l == LifecycleReady
}

// valid は保存された段階が定義された値かを返す。
func (l Lifecycle) valid() bool {
	return l.manageable() || l == LifecycleDeleting
}

// beforeFirstUse は作成の Operation がまだ終わっていない段階かを返す。
func (l Lifecycle) beforeFirstUse() bool {
	return l == LifecycleCreating || l == LifecycleAwaitingFirstBoot
}

// PowerTarget selects the desired power state accepted by a VM.
type PowerTarget uint8

const (
	// PowerTargetRunning sets the desired power state to running.
	PowerTargetRunning PowerTarget = iota + 1
	// PowerTargetStopped sets the desired power state to stopped.
	PowerTargetStopped
)

// Errors classify invalid definitions and conflicting VM states.
var (
	ErrInvalid = errors.New("invalid instance definition")
	ErrState   = errors.New("instance state conflicts with request")
	// ErrInvalidSnapshot は保存された VM の記録が壊れていることを示す。利用者の入力の誤りではない。
	ErrInvalidSnapshot = errors.New("stored instance is invalid")
)

// Snapshot is the immutable-by-copy representation used for persistence and responses.
type Snapshot struct {
	ID, Name, BorrowerID, BorrowerKind, LendingID, TemplateID, SizeID string
	HostID, IPAddress, ActiveOperationID                              string
	Lifecycle                                                         Lifecycle
	Desired, Observed                                                 PowerState
	LookupEnabled                                                     bool
	CreatedAt, ObservedAt                                             time.Time
}

// Creation は借り手が依頼した VM の作成の内容。割当て（ホストと IP）は受付の後で決まる。
type Creation struct {
	ID, Name, TemplateID, SizeID        string
	BorrowerID, BorrowerKind, LendingID string
	OperationID                         string
	LookupEnabled                       bool
	CreatedAt                           time.Time
}

// Instance guards lifecycle and power transitions.
type Instance struct{ state Snapshot }

// maxNameLength は VM の名前の最大の文字数。ホスト名に使えるラベルの長さに合わせる。
const maxNameLength = 63

// CreateVM begins provisioning. Only the worker can report observed power.
func CreateVM(creation *Creation) (Instance, error) {
	if strings.TrimSpace(creation.Name) == "" ||
		utf8.RuneCountInString(creation.Name) > maxNameLength ||
		creation.TemplateID == "" ||
		creation.SizeID == "" {
		return Instance{}, ErrInvalid
	}

	return Instance{state: Snapshot{
		ID:                creation.ID,
		Name:              creation.Name,
		BorrowerID:        creation.BorrowerID,
		BorrowerKind:      creation.BorrowerKind,
		LendingID:         creation.LendingID,
		TemplateID:        creation.TemplateID,
		SizeID:            creation.SizeID,
		HostID:            "",
		IPAddress:         "",
		ActiveOperationID: creation.OperationID,
		Lifecycle:         LifecycleCreating,
		Desired:           PowerRunning,
		Observed:          PowerUnknown,
		LookupEnabled:     creation.LookupEnabled,
		CreatedAt:         creation.CreatedAt,
		ObservedAt:        time.Time{},
	}}, nil
}

// Restore reconstructs the state recorded by the adapter. 保存された値が段階や電源の状態として
// 取りえないときは ErrInvalidSnapshot を返し、壊れた記録から状態遷移を始めない。
func Restore(state *Snapshot) (Instance, error) {
	if state.ID == "" || !state.Lifecycle.valid() || !state.Desired.desirable() ||
		!state.Observed.valid() {
		return Instance{}, ErrInvalidSnapshot
	}

	return Instance{state: *state}, nil
}

// Snapshot returns a copy suitable for persistence.
func (i *Instance) Snapshot() Snapshot { return i.state }

// ID は VM の ID を返す。
func (i *Instance) ID() string { return i.state.ID }

// AssignPlacement は割当台帳で予約したホストと IP を、作成中の VM に記録する。
func (i *Instance) AssignPlacement(hostID, ipAddress string) error {
	if i.state.Lifecycle != LifecycleCreating || hostID == "" || ipAddress == "" {
		return ErrState
	}

	i.state.HostID, i.state.IPAddress = hostID, ipAddress

	return nil
}

// ActiveCreation は作成の Operation が終わっていなければ、その ID を返す。
// この間の削除は、止まった作成を置き換える DeleteAfterInterruptedCreation で受け付ける。
func (i *Instance) ActiveCreation() (string, bool) {
	if !i.state.Lifecycle.beforeFirstUse() || i.state.ActiveOperationID == "" {
		return "", false
	}

	return i.state.ActiveOperationID, true
}

// SetKeyLookupEnabled changes SSH key lookup when the instance can still be managed.
func (i *Instance) SetKeyLookupEnabled(enabled bool) error {
	state := &i.state
	if !state.Lifecycle.manageable() {
		return ErrState
	}

	state.LookupEnabled = enabled

	return nil
}

// ChangePowerState accepts a power operation without anticipating its completion.
func (i *Instance) ChangePowerState(target PowerTarget, operationID string) error {
	state := &i.state
	if !state.Lifecycle.manageable() {
		return ErrState
	}

	if state.ActiveOperationID != "" || operationID == "" {
		return ErrState
	}

	if state.Lifecycle != LifecycleReady {
		return ErrState
	}

	switch target {
	case PowerTargetRunning:
		state.Desired = PowerRunning
	case PowerTargetStopped:
		state.Desired = PowerStopped
	default:
		return ErrInvalid
	}

	state.ActiveOperationID = operationID

	return nil
}

// RequestDeletion marks a manageable VM for asynchronous deletion.
func (i *Instance) RequestDeletion(operationID string) error {
	state := &i.state
	if !state.Lifecycle.manageable() {
		return ErrState
	}

	if state.ActiveOperationID != "" || operationID == "" {
		return ErrState
	}

	state.Lifecycle = LifecycleDeleting
	state.ActiveOperationID = operationID

	return nil
}

// DeleteAfterInterruptedCreation replaces an active creation that failed or is waiting for input.
func (i *Instance) DeleteAfterInterruptedCreation(
	creationID, creationStatus, deletionID string,
) error {
	state := &i.state
	if !state.Lifecycle.beforeFirstUse() {
		return ErrState
	}

	if creationID == "" || state.ActiveOperationID != creationID || deletionID == "" ||
		creationID == deletionID {
		return ErrState
	}

	if creationStatus != "failed" && creationStatus != "waiting_for_input" {
		return ErrState
	}

	state.Lifecycle = LifecycleDeleting
	state.ActiveOperationID = deletionID

	return nil
}
