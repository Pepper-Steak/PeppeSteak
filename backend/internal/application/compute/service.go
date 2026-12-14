package compute

import (
	"context"
	"slices"
	"strconv"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/idempotency"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/retry"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

// Commands supported by the VM service.
const (
	Create = domain.Create
	Start  = domain.Start
	Stop   = domain.Stop
	Delete = domain.Delete
	Lookup = domain.Lookup
)

// CreateInstanceCommand contains only the values needed to create a VM.
type CreateInstanceCommand struct {
	BorrowerID, IdempotencyKey, Name, TemplateID, SizeID string
	KeyLookupEnabled                                     bool
}

// PowerState is the desired power state accepted by ChangePowerState.
type PowerState = domain.PowerTarget

const (
	// PowerStateRunning requests starting the instance.
	PowerStateRunning = domain.PowerTargetRunning
	// PowerStateStopped requests stopping the instance.
	PowerStateStopped = domain.PowerTargetStopped
)

// ChangePowerStateCommand identifies an instance and its desired power state.
type ChangePowerStateCommand struct {
	InstanceID, IdempotencyKey string
	State                      PowerState
}

// DeleteInstanceCommand contains the values needed to request instance deletion.
type DeleteInstanceCommand struct {
	InstanceID, IdempotencyKey string
}

// SetKeyLookupCommand contains the values needed to change SSH key lookup.
type SetKeyLookupCommand struct {
	InstanceID string
	Enabled    bool
}

type instanceOperationAcceptance struct {
	Caller                     appactor.Principal
	InstanceID, IdempotencyKey string
	Request                    processmanager.RequestIdentity
	Kind                       string
	Steps                      []string
}

// Service coordinates VM mutations within a serialized transaction.
type Service struct {
	store Store
	clock clock.Clock
}

// NewService wires the transactional store and clock.
func NewService(
	store Store,
	current clock.Clock,
) *Service {
	return &Service{store: store, clock: current}
}

func conflict(code string) error {
	return apperror.New(apperror.KindConflict, code, "request conflicts with current state")
}

const stateConflictMessage = "request conflicts with current state"

// CreateInstance authorizes the borrower and accepts VM creation with its receipt atomically.
func (s *Service) CreateInstance(
	ctx context.Context,
	caller appactor.Principal,
	command CreateInstanceCommand,
) (processmanager.OperationView, error) {
	request := computeRequestIdentity(
		Create, command.BorrowerID, command.IdempotencyKey, command.Name,
		command.TemplateID, command.SizeID, command.KeyLookupEnabled,
	)

	return s.submitOperation(ctx, command.IdempotencyKey, func(
		tx Tx,
		now time.Time,
	) (processmanager.OperationView, error) {
		return acceptCreation(ctx, tx, caller.UserID, command, request, now)
	})
}

// ChangePowerState starts or stops an instance with a typed desired state.
func (s *Service) ChangePowerState(
	ctx context.Context,
	caller appactor.Principal,
	command ChangePowerStateCommand,
) (processmanager.OperationView, error) {
	details, err := powerStateDetails(command.State)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	request := computeRequestIdentity(
		details.Action, command.InstanceID, command.IdempotencyKey, "", "", "", false,
	)

	return s.submitOperation(ctx, command.IdempotencyKey, func(
		tx Tx,
		now time.Time,
	) (processmanager.OperationView, error) {
		return acceptInstanceOperation(
			ctx, tx, instanceOperationAcceptance{
				Caller: caller, InstanceID: command.InstanceID,
				IdempotencyKey: command.IdempotencyKey, Request: request,
				Kind: details.Action, Steps: []string{details.Step},
			}, now,
			func(instance *domain.Instance, operationID string) error {
				return instance.ChangePowerState(details.Target, operationID)
			},
		)
	})
}

// DeleteInstance accepts deletion for the borrower that owns the instance.
func (s *Service) DeleteInstance(
	ctx context.Context,
	caller appactor.Principal,
	command DeleteInstanceCommand,
) (processmanager.OperationView, error) {
	request := computeRequestIdentity(
		Delete, command.InstanceID, command.IdempotencyKey, "", "", "", false,
	)

	return s.submitOperation(ctx, command.IdempotencyKey, func(
		tx Tx,
		now time.Time,
	) (processmanager.OperationView, error) {
		return acceptInstanceOperation(
			ctx, tx, instanceOperationAcceptance{
				Caller: caller, InstanceID: command.InstanceID,
				IdempotencyKey: command.IdempotencyKey, Request: request,
				Kind: Delete, Steps: nil,
			}, now,
			func(instance *domain.Instance, operationID string) error {
				return deleteInstance(ctx, tx, instance, operationID, now)
			},
		)
	})
}

// SetKeyLookup changes SSH key lookup without creating an asynchronous Operation.
func (s *Service) SetKeyLookup(
	ctx context.Context,
	caller appactor.Principal,
	command SetKeyLookupCommand,
) (InstanceView, error) {
	return retry.InTransaction(
		ctx,
		s.store,
		ErrConcurrentUpdate,
		func(tx Tx) (InstanceView, error) {
			return updateKeyLookup(ctx, tx, caller, command, s.clock.Now().UTC())
		},
	)
}

func updateKeyLookup(
	ctx context.Context,
	tx Tx,
	caller appactor.Principal,
	command SetKeyLookupCommand,
	now time.Time,
) (InstanceView, error) {
	state, scope, err := authorizeInstance(ctx, tx, caller.UserID, command.InstanceID, now)
	if err != nil {
		return InstanceView{}, err
	}

	lease, err := tx.Lease(ctx, scope.Borrower.ID, state.LendingID)
	if err != nil {
		return InstanceView{}, err
	}

	if !lease.available(state.LendingID, now) {
		return InstanceView{}, conflict(apperror.CodeLendingInactive)
	}

	instance, err := domain.Restore(&state)
	if err != nil {
		return InstanceView{}, err
	}

	err = instance.SetKeyLookupEnabled(command.Enabled)
	if err != nil {
		return InstanceView{}, mutationError(err)
	}

	state = instance.Snapshot()

	err = tx.Save(ctx, &state)
	if err != nil {
		return InstanceView{}, err
	}

	return instanceView(&state), nil
}

func (s *Service) submitOperation(
	ctx context.Context,
	key string,
	accept func(Tx, time.Time) (processmanager.OperationView, error),
) (processmanager.OperationView, error) {
	err := idempotency.ValidateKey(key)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	return retry.InTransaction(
		ctx, s.store, ErrConcurrentUpdate,
		func(tx Tx) (processmanager.OperationView, error) {
			return accept(tx, s.clock.Now().UTC())
		},
	)
}

func acceptCreation(
	ctx context.Context,
	tx Tx,
	actor string,
	command CreateInstanceCommand,
	request processmanager.RequestIdentity,
	now time.Time,
) (processmanager.OperationView, error) {
	replay, found, err := replayReceipt(ctx, tx, actor, command.IdempotencyKey, request, now)
	if err != nil || found {
		return replay, err
	}

	scope, err := authorizeBorrower(ctx, tx, actor, command.BorrowerID, now)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	lease, err := tx.Lease(ctx, scope.Borrower.ID, "")
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if !lease.available("", now) {
		return processmanager.OperationView{}, conflict(apperror.CodeLendingInactive)
	}

	operationID := tx.NewID("operation")

	state, keys, err := createVM(ctx, tx, scope, &lease, command, operationID, now)
	if err != nil {
		return processmanager.OperationView{}, mutationError(err)
	}

	err = tx.Save(ctx, &state)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	view := acceptedOperation(
		Create,
		actor,
		operationID,
		&state,
		now,
		"clone_template",
		"configure_cloud_init",
		"configure_firewall",
		"power_on",
		"await_host_key",
	)
	err = recordOperation(ctx, tx, actor, command.IdempotencyKey, request, &view, keys)

	return view, err
}

func acceptInstanceOperation(
	ctx context.Context,
	tx Tx,
	acceptance instanceOperationAcceptance,
	now time.Time,
	mutate func(*domain.Instance, string) error,
) (processmanager.OperationView, error) {
	caller := acceptance.Caller

	replay, found, err := replayReceipt(
		ctx, tx, caller.UserID, acceptance.IdempotencyKey, acceptance.Request, now,
	)
	if err != nil || found {
		return replay, err
	}

	state, scope, err := authorizeInstance(ctx, tx, caller.UserID, acceptance.InstanceID, now)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	lease, err := tx.Lease(ctx, scope.Borrower.ID, state.LendingID)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if !lease.available(state.LendingID, now) {
		return processmanager.OperationView{}, conflict(apperror.CodeLendingInactive)
	}

	instance, err := domain.Restore(&state)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	operationID := tx.NewID("operation")

	err = mutate(&instance, operationID)
	if err != nil {
		return processmanager.OperationView{}, mutationError(err)
	}

	state = instance.Snapshot()

	err = tx.Save(ctx, &state)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	view := acceptedOperation(
		acceptance.Kind, caller.UserID, operationID, &state, now, acceptance.Steps...,
	)
	err = recordOperation(
		ctx, tx, caller.UserID, acceptance.IdempotencyKey, acceptance.Request, &view, nil,
	)

	return view, err
}

func recordOperation(
	ctx context.Context,
	tx Tx,
	actor, key string,
	request processmanager.RequestIdentity,
	operation *processmanager.OperationView,
	keys []string,
) error {
	receipt := processmanager.Receipt{
		ActorID: actor, Key: key, Request: request, Operation: *operation,
	}

	err := tx.AddReceipt(ctx, &receipt)
	if err != nil {
		return err
	}

	return tx.SaveOperationKeys(ctx, operation.ID, keys)
}

func authorizeBorrower(
	ctx context.Context,
	tx Tx,
	actor, borrowerID string,
	now time.Time,
) (Scope, error) {
	scope, err := tx.Scope(ctx, borrowerID, now)
	if err != nil {
		return Scope{}, err
	}

	if scope.Borrower.ID != borrowerID || !scope.permits(actor) {
		return Scope{}, apperror.NotFound(apperror.CodeBorrowerNotFound)
	}

	return scope, nil
}

func authorizeInstance(
	ctx context.Context,
	tx Tx,
	actor, instanceID string,
	now time.Time,
) (domain.Snapshot, Scope, error) {
	state, err := tx.Instance(ctx, instanceID)
	if err != nil {
		return state, Scope{}, err
	}

	scope, err := tx.Scope(ctx, state.BorrowerID, now)
	if err != nil {
		return state, Scope{}, err
	}

	if scope.Borrower.ID != state.BorrowerID || !scope.permits(actor) {
		return state, Scope{}, apperror.NotFound(apperror.CodeInstanceNotFound)
	}

	return state, scope, nil
}

func (scope Scope) permits(actor string) bool {
	switch scope.Borrower.Kind {
	case appactor.BorrowerKindUser:
		return actor == scope.Borrower.ID
	case appactor.BorrowerKindOrganization:
		return slices.Contains(scope.Members, actor)
	default:
		return false
	}
}

func mutationError(err error) error {
	return apperror.Map(err, mutationErrors)
}

//nolint:gochecknoglobals // immutable domain-to-API error lookup table
var mutationErrors = []apperror.Mapping{
	{
		Target:  domain.ErrState,
		Kind:    apperror.KindConflict,
		Code:    "instance.state_conflict",
		Field:   "",
		Message: stateConflictMessage,
	},
	{
		Target:  domain.ErrInvalid,
		Kind:    apperror.KindInvalid,
		Code:    "instance.invalid",
		Field:   "instance",
		Message: "invalid instance definition",
	},
}

type powerStateOperation struct {
	Action string
	Step   string
	Target domain.PowerTarget
}

func powerStateDetails(state PowerState) (powerStateOperation, error) {
	switch state {
	case PowerStateRunning:
		return powerStateOperation{
			Action: Start, Step: "power_on", Target: domain.PowerTargetRunning,
		}, nil
	case PowerStateStopped:
		return powerStateOperation{
			Action: Stop, Step: "power_off", Target: domain.PowerTargetStopped,
		}, nil
	default:
		return powerStateOperation{}, apperror.Invalid(
			"state",
			"instance.invalid_power_state",
			"invalid power state",
		)
	}
}

func createVM(
	ctx context.Context,
	tx Tx,
	scope Scope,
	lease *Lease,
	command CreateInstanceCommand,
	operationID string,
	now time.Time,
) (domain.Snapshot, []string, error) {
	instance, err := domain.CreateVM(&domain.Creation{
		ID:            tx.NewID("instance"),
		Name:          command.Name,
		TemplateID:    command.TemplateID,
		SizeID:        command.SizeID,
		BorrowerID:    scope.Borrower.ID,
		BorrowerKind:  scope.Borrower.Kind,
		LendingID:     lease.ID,
		OperationID:   operationID,
		LookupEnabled: command.KeyLookupEnabled,
		CreatedAt:     now,
	})
	if err != nil {
		return domain.Snapshot{}, nil, err
	}

	reservation, err := allocate(ctx, tx, lease, command.TemplateID, command.SizeID)
	if err != nil {
		return domain.Snapshot{}, nil, err
	}

	err = instance.AssignPlacement(reservation.HostID, reservation.IPAddress)
	if err != nil {
		return domain.Snapshot{}, nil, err
	}

	keys, err := borrowerPublicKeys(ctx, tx, scope)
	if err != nil {
		return domain.Snapshot{}, nil, err
	}

	state := instance.Snapshot()

	return state, keys, tx.Reserve(ctx, state.ID, lease.ID, reservation)
}

// allocate は有効なテンプレートとサイズの組み合わせについて、貸出の残りの資源から割当てを決める。
func allocate(
	ctx context.Context,
	tx Tx,
	lease *Lease,
	templateID, sizeID string,
) (lending.Reservation, error) {
	offer, err := tx.Offer(ctx, templateID, sizeID)
	if err != nil {
		return lending.Reservation{}, err
	}

	if !offer.Enabled {
		return lending.Reservation{}, apperror.Invalid(
			"templateId",
			"template.disabled",
			"template is disabled",
		)
	}

	allocation := lending.Allocation{
		Remaining: lease.Free,
		Hosts:     offer.Hosts,
		SpareIPs:  lease.SpareIPs,
		FreeIPs:   lease.FreeIPs,
	}

	return lending.AllocateVM(&allocation, offer.Size)
}

// borrowerPublicKeys は VM に配る公開鍵を集める。個人は本人、組織は所属するメンバーの鍵を使う。
func borrowerPublicKeys(ctx context.Context, tx Tx, scope Scope) ([]string, error) {
	users := scope.Members
	if scope.Borrower.Kind == appactor.BorrowerKindUser {
		users = []string{scope.Borrower.ID}
	}

	var keys []string

	for _, user := range users {
		registered, err := tx.PublicKeys(ctx, user)
		if err != nil {
			return nil, err
		}

		keys = append(keys, registered...)
	}

	return keys, nil
}

func acceptedOperation(
	kind, actor, id string,
	state *domain.Snapshot,
	now time.Time,
	names ...string,
) processmanager.OperationView {
	return processmanager.OperationView{
		ID:          id,
		Kind:        kind,
		TargetType:  processmanager.TargetInstance,
		TargetID:    state.ID,
		Borrower:    processmanager.BorrowerData{ID: state.BorrowerID, Kind: state.BorrowerKind},
		LendingID:   state.LendingID,
		RequestedBy: actor,
		Status:      processmanager.StatusPending,
		Steps:       processmanager.PendingSteps(names...),
		Failure:     nil,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func replayReceipt(
	ctx context.Context,
	tx Tx,
	actor, key string,
	request processmanager.RequestIdentity,
	now time.Time,
) (processmanager.OperationView, bool, error) {
	var empty processmanager.OperationView

	receipt, found, err := tx.FindReceipt(ctx, actor, key)
	if err != nil || !found {
		return empty, false, err
	}

	err = processmanager.ValidateReplay(
		&receipt,
		request,
		"key belongs to another request",
	)
	if err != nil {
		return empty, false, err
	}

	scope, err := tx.Scope(ctx, receipt.Operation.Borrower.ID, now)
	if err != nil {
		return empty, false, err
	}

	if scope.Borrower != receipt.Operation.Borrower || !scope.permits(actor) {
		return empty, false, apperror.NotFound(apperror.CodeOperationNotFound)
	}

	return receipt.Operation, true, nil
}

func computeRequestIdentity(
	action, target, key, name, templateID, sizeID string,
	lookupEnabled bool,
) processmanager.RequestIdentity {
	return processmanager.NewRequestIdentity(
		"compute", action, target, key, name, templateID, sizeID, strconv.FormatBool(lookupEnabled),
	)
}

func (lease *Lease) available(originalID string, now time.Time) bool {
	return lending.CanAcceptWork(lease.Status, lease.ExpiresAt, now) &&
		(originalID == "" || originalID == lease.ID)
}

// instanceView は保存した VM の状態を presentation に渡す DTO に変換する。
func instanceView(state *domain.Snapshot) InstanceView {
	borrower := appactor.BorrowerReference{UserID: state.BorrowerID, OrganizationID: ""}
	if state.BorrowerKind == appactor.BorrowerKindOrganization {
		borrower = appactor.BorrowerReference{UserID: "", OrganizationID: state.BorrowerID}
	}

	return InstanceView{
		ID:                state.ID,
		Name:              state.Name,
		LendingID:         state.LendingID,
		TemplateID:        state.TemplateID,
		SizeID:            state.SizeID,
		Borrower:          borrower,
		Lifecycle:         string(state.Lifecycle),
		DesiredState:      string(state.Desired),
		ObservedState:     string(state.Observed),
		IPAddress:         state.IPAddress,
		ActiveOperationID: state.ActiveOperationID,
		KeyLookupEnabled:  state.LookupEnabled,
		CreatedAt:         state.CreatedAt,
		ObservedAt:        state.ObservedAt,
	}
}
