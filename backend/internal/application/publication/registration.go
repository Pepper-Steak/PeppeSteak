package publication

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

// CreateEndpointCommand is the request content compared on replay.
type CreateEndpointCommand struct {
	BorrowerID string
	PublicName string
	InstanceID string
	Port       int
}

// Registrations accepts and tracks requests to publish or remove VM services.
type Registrations struct {
	store    RegistrationStore
	access   RegistrationAccess
	now      func() time.Time
	reserved []string
}

// NewRegistrations connects the storage, identity and clock ports and additional reserved labels.
func NewRegistrations(
	store RegistrationStore,
	access RegistrationAccess,
	now func() time.Time,
	reserved []string,
) *Registrations {
	return &Registrations{store: store, access: access, now: now, reserved: slices.Clone(reserved)}
}

type registrationAttempt struct {
	key, actor string
	borrower   identity.BorrowerReference
	now        time.Time
}

const maxPublicationAttempts = 3

// Create authorizes the borrower and accepts a publication atomically.
func (s *Registrations) Create(
	ctx context.Context,
	key string,
	command CreateEndpointCommand,
) (lending.OperationView, error) {
	caller, err := identity.PrincipalFromContext(ctx)
	if err != nil {
		return lending.OperationView{}, err
	}

	err = lending.ValidateIdempotencyKey(key)
	if err != nil {
		return lending.OperationView{}, err
	}

	for range maxPublicationAttempts {
		now := s.now().UTC()

		borrower, err := s.actingBorrower(ctx, caller.UserID, command.BorrowerID, now)
		if err != nil {
			return lending.OperationView{}, err
		}

		if s.store == nil {
			return lending.OperationView{}, unavailable(
				"api.not_implemented",
				"publication persistence is unavailable",
			)
		}

		attempt := registrationAttempt{key: key, actor: caller.UserID, borrower: borrower, now: now}

		var accepted lending.OperationView

		err = s.store.Transact(ctx, func(tx RegistrationTx) error {
			var acceptErr error

			accepted, acceptErr = s.accept(ctx, tx, &attempt, command)

			return acceptErr
		})
		if errors.Is(err, ErrConcurrentUpdate) {
			continue
		}

		if err != nil {
			return lending.OperationView{}, err
		}

		return accepted, nil
	}

	return lending.OperationView{}, concurrentUpdate()
}

func (s *Registrations) accept(
	ctx context.Context,
	tx RegistrationTx,
	attempt *registrationAttempt,
	command CreateEndpointCommand,
) (lending.OperationView, error) {
	receipt, found, err := tx.FindReceipt(ctx, attempt.actor, attempt.key)
	if err != nil {
		return lending.OperationView{}, err
	}

	if found {
		return replay(&receipt, attempt.borrower, command)
	}

	name, err := domain.NewPublicName(command.PublicName, s.reserved)
	if err != nil {
		return lending.OperationView{}, registrationError(err)
	}

	target := domain.EndpointTarget{InstanceID: command.InstanceID, Port: command.Port}

	err = target.Validate()
	if err != nil {
		return lending.OperationView{}, registrationError(err)
	}

	lease, err := eligibleLending(ctx, tx, attempt, command.InstanceID)
	if err != nil {
		return lending.OperationView{}, err
	}

	claim, err := tx.Name(ctx, name.Name())
	if err != nil {
		return lending.OperationView{}, err
	}

	reserve, err := claim.CheckRegistration(lease.ID, lease.Quota, attempt.now)
	if err != nil {
		return lending.OperationView{}, registrationError(err)
	}

	endpointID, operationID := tx.NewID("endpoint"), tx.NewID("operation")

	endpoint, err := domain.NewEndpoint(domain.EndpointID(endpointID), name, target, operationID)
	if err != nil {
		return lending.OperationView{}, err
	}

	operation := registrationOperation(attempt, lease.ID, endpointID, operationID)
	err = tx.Register(ctx, &Registration{
		Key: attempt.key, Receipt: RegistrationReceipt{Command: command, Operation: operation},
		Name: name, Endpoint: endpoint, ReserveQuota: reserve,
	})

	return operation, err
}

func eligibleLending(
	ctx context.Context,
	tx RegistrationTx,
	attempt *registrationAttempt,
	instanceID string,
) (RegistrationLending, error) {
	lease, err := tx.Lending(ctx, attempt.borrower)
	if err != nil {
		return RegistrationLending{}, err
	}

	if lease.ID == "" || lease.Borrower != attempt.borrower {
		return RegistrationLending{}, apperror.NotFound("lending.not_found")
	}

	if !lending.CanAcceptWork(lease.Status, lease.ExpiresAt, attempt.now) {
		return RegistrationLending{}, conflict(
			"lending.inactive",
			"lending must be active and within its deadline",
		)
	}

	instance, err := tx.Instance(ctx, instanceID)
	if err != nil {
		return RegistrationLending{}, err
	}

	if instance.Borrower != attempt.borrower || instance.LendingID != lease.ID {
		return RegistrationLending{}, apperror.NotFound("instance.not_found")
	}

	return lease, nil
}

func registrationError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidPublicName):
		return apperror.Invalid(
			"publicName",
			"public_name.invalid",
			"specify a single lowercase DNS label",
		)
	case errors.Is(err, domain.ErrReservedPublicName):
		return apperror.Invalid("publicName", "public_name.reserved", "public name is reserved")
	case errors.Is(err, domain.ErrInvalidInstance):
		return apperror.Invalid("instanceId", "instance.invalid_id", "instance ID is required")
	case errors.Is(err, domain.ErrInvalidPort):
		return apperror.Invalid("port", "endpoint.invalid_port", "port must be between 1 and 65535")
	case errors.Is(err, domain.ErrPublicNameOccupied):
		return conflict("public_name.unavailable", "public name is unavailable")
	case errors.Is(err, domain.ErrNameQuotaExceeded):
		return conflict("lending.quota_exceeded", "usage exceeds the public name quota")
	case errors.Is(err, domain.ErrNameQuotaUnknown):
		return apperror.New(
			apperror.KindServiceUnavailable,
			"publication.quota_unavailable",
			"public name quota is unavailable",
		)
	default:
		return err
	}
}

func conflict(code, message string) error {
	return apperror.New(apperror.KindConflict, code, message)
}

func concurrentUpdate() error {
	return conflict("request.concurrent_update", "the data changed while saving; try again")
}

func unavailable(code, message string) error {
	return apperror.New(apperror.KindUnavailable, code, message)
}
