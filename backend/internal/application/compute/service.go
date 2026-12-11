package compute

import (
	"context"
	"errors"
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

// Command contains the normalized request used for idempotency comparison.
type Command struct {
	Action, Target, Key, Name, TemplateID, SizeID string
	LookupEnabled                                 bool
}

// Result contains Instance only for Lookup and Operation only for asynchronous commands,
// including replays of the original receipt.
type Result struct {
	Instance  InstanceView
	Operation processmanager.OperationView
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

// Execute authorizes the actor and commits the mutation and any receipt together.
func (s *Service) Execute(
	ctx context.Context,
	caller appactor.Principal,
	cmd Command,
) (Result, error) {
	var err error
	if cmd.Action != Lookup {
		err = idempotency.ValidateKey(cmd.Key)
		if err != nil {
			return Result{}, err
		}
	}

	if s == nil || s.store == nil {
		return Result{}, apperror.NotImplemented("VM persistence is unavailable")
	}

	return retry.OnConflict(ErrConcurrentUpdate, func() (Result, error) {
		var result Result

		txErr := s.store.Transact(ctx, func(tx Tx) error {
			var runErr error

			result, runErr = execute(ctx, tx, caller.UserID, cmd, s.clock.Now().UTC())

			return runErr
		})
		if txErr != nil {
			return Result{}, txErr
		}

		return result, nil
	})
}

func authorize(tx Tx, cmd Command, actor string, now time.Time) (domain.Snapshot, Scope, error) {
	var state domain.Snapshot

	borrower := cmd.Target
	if cmd.Action != Create {
		var err error

		state, err = tx.Instance(cmd.Target)
		if err != nil {
			return state, Scope{}, err
		}

		borrower = state.BorrowerID
	}

	scope, err := tx.Scope(borrower, now)
	if err != nil {
		return state, Scope{}, err
	}

	if scope.Borrower.ID != borrower || !scope.permits(actor) {
		code := "instance.not_found"
		if cmd.Action == Create {
			code = "borrower.not_found"
		}

		return state, Scope{}, apperror.NotFound(code)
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

func execute(ctx context.Context, tx Tx, actor string, cmd Command, now time.Time) (Result, error) {
	replay, found, err := replayReceipt(ctx, tx, actor, cmd, now)
	if err != nil || found {
		var result Result

		result.Operation = replay

		return result, err
	}

	state, scope, err := authorize(tx, cmd, actor, now)
	if err != nil {
		return Result{}, err
	}

	lease, err := tx.Lease(scope.Borrower.ID, state.LendingID)
	if err != nil {
		return Result{}, err
	}

	if !lease.available(state.LendingID, now) {
		return Result{}, conflict("lending.inactive")
	}

	var (
		keys        []string
		operationID string
	)
	if cmd.Action != Lookup {
		operationID = tx.NewID("operation")
	}

	if cmd.Action == Create {
		state, keys, err = createVM(tx, scope, &lease, cmd, operationID, now)
	} else {
		state, err = applyToInstance(tx, &state, cmd, operationID, now)
	}

	if errors.Is(err, domain.ErrState) {
		return Result{}, conflict("instance.state_conflict")
	}

	if errors.Is(err, domain.ErrInvalid) {
		return Result{}, apperror.Invalid(
			"instance",
			"instance.invalid",
			"invalid instance definition",
		)
	}

	if err != nil {
		return Result{}, err
	}

	err = tx.Save(&state)
	if err != nil {
		return Result{}, err
	}

	if cmd.Action == Lookup {
		var result Result

		result.Instance = instanceView(&state)

		return result, nil
	}

	var result Result

	result.Operation = operation(cmd.Action, actor, operationID, &state, now)
	err = recordOperation(ctx, tx, actor, cmd, &result.Operation, keys)

	return result, err
}

func recordOperation(
	ctx context.Context,
	tx Tx,
	actor string,
	cmd Command,
	operation *processmanager.OperationView,
	keys []string,
) error {
	receipt := processmanager.Receipt{
		ActorID:   actor,
		Key:       cmd.Key,
		Request:   computeRequestIdentity(cmd),
		Operation: *operation,
	}

	err := tx.AddReceipt(ctx, &receipt)
	if err != nil {
		return err
	}

	return tx.SaveOperationKeys(operation.ID, keys)
}

func createVM(
	tx Tx,
	scope Scope,
	lease *Lease,
	cmd Command,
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
			Name:              cmd.Name,
			TemplateID:        cmd.TemplateID,
			SizeID:            cmd.SizeID,
			BorrowerID:        scope.Borrower.ID,
			BorrowerKind:      scope.Borrower.Kind,
			LendingID:         lease.ID,
			ActiveOperationID: operationID,
			LookupEnabled:     cmd.LookupEnabled,
			CreatedAt:         now,
		},
	)

	state := instance.Snapshot()
	if err != nil {
		return state, nil, err
	}

	offer, err := tx.Offer(cmd.TemplateID, cmd.SizeID)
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

func operation(
	action, actor, id string,
	state *domain.Snapshot,
	now time.Time,
) processmanager.OperationView {
	var names []string

	switch action {
	case Create:
		names = []string{
			"clone_template",
			"configure_cloud_init",
			"configure_firewall",
			"power_on",
			"await_host_key",
		}
	case Start:
		names = []string{"power_on"}
	case Stop:
		names = []string{"power_off"}
	default:
		// Delete steps await issue #29.
		names = nil
	}

	steps := make([]processmanager.OperationStepView, 0, len(names))
	for _, name := range names {
		steps = append(steps, processmanager.OperationStepView{Name: name, Status: "pending"})
	}

	return processmanager.OperationView{
		ID:          id,
		Kind:        action,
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
	actor string,
	cmd Command,
	now time.Time,
) (processmanager.OperationView, bool, error) {
	var empty processmanager.OperationView
	if cmd.Action == Lookup {
		return empty, false, nil
	}

	receipt, found, err := tx.FindReceipt(ctx, actor, cmd.Key)
	if err != nil || !found {
		return empty, false, err
	}

	err = processmanager.ValidateReplay(
		&receipt,
		computeRequestIdentity(cmd),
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

func computeRequestIdentity(command Command) processmanager.RequestIdentity {
	return processmanager.NewRequestIdentity(
		"compute", command.Action, command.Target, command.Key, command.Name,
		command.TemplateID, command.SizeID, strconv.FormatBool(command.LookupEnabled),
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
