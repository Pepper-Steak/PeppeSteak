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
			func(state *domain.Snapshot, operationID string) error {
				return applyPowerState(state, details.Target, operationID)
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
			func(state *domain.Snapshot, operationID string) error {
				return deleteInstance(tx, state, operationID, now)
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
	if s == nil || s.store == nil {
		return InstanceView{}, apperror.NotImplemented("VM persistence is unavailable")
	}

	return retry.OnConflict(ErrConcurrentUpdate, func() (InstanceView, error) {
		var view InstanceView

		err := s.store.Transact(ctx, func(tx Tx) error {
			var updateErr error

			view, updateErr = updateKeyLookup(
				tx, caller, command, s.clock.Now().UTC(),
			)

			return updateErr
		})
		if err != nil {
			return InstanceView{}, err
		}

		return view, nil
	})
}

func updateKeyLookup(
	tx Tx,
	caller appactor.Principal,
	command SetKeyLookupCommand,
	now time.Time,
) (InstanceView, error) {
	state, scope, err := authorizeInstance(tx, caller.UserID, command.InstanceID, now)
	if err != nil {
		return InstanceView{}, err
	}

	lease, err := tx.Lease(scope.Borrower.ID, state.LendingID)
	if err != nil {
		return InstanceView{}, err
	}

	if !lease.available(state.LendingID, now) {
		return InstanceView{}, conflict("lending.inactive")
	}

	instance := domain.Restore(&state)

	err = instance.SetKeyLookupEnabled(command.Enabled)
	if err != nil {
		return InstanceView{}, mutationError(err)
	}

	state = instance.Snapshot()

	err = tx.Save(&state)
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

	if s == nil || s.store == nil {
		return processmanager.OperationView{}, apperror.NotImplemented(
			"VM persistence is unavailable",
		)
	}

	return retry.OnConflict(ErrConcurrentUpdate, func() (processmanager.OperationView, error) {
		var view processmanager.OperationView

		err := s.store.Transact(ctx, func(tx Tx) error {
			var acceptErr error

			view, acceptErr = accept(tx, s.clock.Now().UTC())

			return acceptErr
		})
		if err != nil {
			return processmanager.OperationView{}, err
		}

		return view, nil
	})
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

	scope, err := authorizeBorrower(tx, actor, command.BorrowerID, now)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	lease, err := tx.Lease(scope.Borrower.ID, "")
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if !lease.available("", now) {
		return processmanager.OperationView{}, conflict("lending.inactive")
	}

	operationID := tx.NewID("operation")

	state, keys, err := createVM(tx, scope, &lease, command, operationID, now)
	if err != nil {
		return processmanager.OperationView{}, mutationError(err)
	}

	err = tx.Save(&state)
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
	mutate func(*domain.Snapshot, string) error,
) (processmanager.OperationView, error) {
	caller := acceptance.Caller

	replay, found, err := replayReceipt(
		ctx, tx, caller.UserID, acceptance.IdempotencyKey, acceptance.Request, now,
	)
	if err != nil || found {
		return replay, err
	}

	state, scope, err := authorizeInstance(tx, caller.UserID, acceptance.InstanceID, now)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	lease, err := tx.Lease(scope.Borrower.ID, state.LendingID)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if !lease.available(state.LendingID, now) {
		return processmanager.OperationView{}, conflict("lending.inactive")
	}

	operationID := tx.NewID("operation")

	err = mutate(&state, operationID)
	if err != nil {
		return processmanager.OperationView{}, mutationError(err)
	}

	err = tx.Save(&state)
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

	return tx.SaveOperationKeys(operation.ID, keys)
}

func authorizeBorrower(tx Tx, actor, borrowerID string, now time.Time) (Scope, error) {
	scope, err := tx.Scope(borrowerID, now)
	if err != nil {
		return Scope{}, err
	}

	if scope.Borrower.ID != borrowerID || !scope.permits(actor) {
		return Scope{}, apperror.NotFound("borrower.not_found")
	}

	return scope, nil
}

func authorizeInstance(
	tx Tx,
	actor, instanceID string,
	now time.Time,
) (domain.Snapshot, Scope, error) {
	state, err := tx.Instance(instanceID)
	if err != nil {
		return state, Scope{}, err
	}

	scope, err := tx.Scope(state.BorrowerID, now)
	if err != nil {
		return state, Scope{}, err
	}

	if scope.Borrower.ID != state.BorrowerID || !scope.permits(actor) {
		return state, Scope{}, apperror.NotFound("instance.not_found")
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
	tx Tx,
	scope Scope,
	lease *Lease,
	command CreateInstanceCommand,
	operationID string,
	now time.Time,
) (domain.Snapshot, []string, error) {
	instance, err := domain.CreateVM(
		&domain.Snapshot{
			HostID:            "",
			IPAddress:         "",
			Lifecycle:         "",
			Desired:           "",
			Observed:          "",
			ObservedAt:        time.Time{},
			ID:                tx.NewID("instance"),
			Name:              command.Name,
			TemplateID:        command.TemplateID,
			SizeID:            command.SizeID,
			BorrowerID:        scope.Borrower.ID,
			BorrowerKind:      scope.Borrower.Kind,
			LendingID:         lease.ID,
			ActiveOperationID: operationID,
			LookupEnabled:     command.KeyLookupEnabled,
			CreatedAt:         now,
		},
	)

	state := instance.Snapshot()
	if err != nil {
		return state, nil, err
	}

	offer, err := tx.Offer(command.TemplateID, command.SizeID)
	if err != nil {
		return state, nil, err
	}

	if !offer.Enabled {
		return state, nil, apperror.Invalid(
			"templateId",
			"template.disabled",
			"template is disabled",
		)
	}

	ledger := lending.AllocationLedger{
		Remaining: lease.Free,
		Hosts:     offer.Hosts,
		SpareIPs:  lease.SpareIPs,
		FreeIPs:   lease.FreeIPs,
	}

	reservation, err := lending.AllocateVM(&ledger, offer.Size)
	if err != nil {
		return state, nil, err
	}

	state.HostID, state.IPAddress = reservation.HostID, reservation.IPAddress

	users := scope.Members
	if scope.Borrower.Kind == appactor.BorrowerKindUser {
		users = []string{scope.Borrower.ID}
	}

	var keys []string

	for _, user := range users {
		registered, keyErr := tx.PublicKeys(user)
		if keyErr != nil {
			return state, nil, keyErr
		}

		keys = append(keys, registered...)
	}

	err = tx.Reserve(state.ID, lease.ID, reservation)

	return state, keys, err
}

func acceptedOperation(
	kind, actor, id string,
	state *domain.Snapshot,
	now time.Time,
	names ...string,
) processmanager.OperationView {
	steps := make([]processmanager.OperationStepView, 0, len(names))
	for _, name := range names {
		steps = append(steps, processmanager.OperationStepView{Name: name, Status: "pending"})
	}

	return processmanager.OperationView{
		ID:          id,
		Kind:        kind,
		TargetType:  operationTargetInstance,
		TargetID:    state.ID,
		Borrower:    processmanager.BorrowerData{ID: state.BorrowerID, Kind: state.BorrowerKind},
		LendingID:   state.LendingID,
		RequestedBy: actor,
		Status:      "pending",
		Steps:       steps,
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

	scope, err := tx.Scope(receipt.Operation.Borrower.ID, now)
	if err != nil {
		return empty, false, err
	}

	if scope.Borrower != receipt.Operation.Borrower || !scope.permits(actor) {
		return empty, false, apperror.NotFound("operation.not_found")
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
	return lending.IsActiveStatus(lease.Status) && now.Before(lease.ExpiresAt) &&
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
		Lifecycle:         state.Lifecycle,
		DesiredState:      state.Desired,
		ObservedState:     state.Observed,
		IPAddress:         state.IPAddress,
		ActiveOperationID: state.ActiveOperationID,
		KeyLookupEnabled:  state.LookupEnabled,
		CreatedAt:         state.CreatedAt,
		ObservedAt:        state.ObservedAt,
	}
}
