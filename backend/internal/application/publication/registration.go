package publication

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
	clock    clock.Clock
	reserved []string
}

// NewRegistrations connects the storage, identity and clock ports and additional reserved labels.
func NewRegistrations(
	store RegistrationStore,
	access RegistrationAccess,
	current clock.Clock,
	reserved []string,
) *Registrations {
	return &Registrations{
		store:    store,
		access:   access,
		clock:    current,
		reserved: slices.Clone(reserved),
	}
}

type registrationAttempt struct {
	key, actor string
	borrower   appactor.BorrowerReference
	now        time.Time
}

// Create authorizes the borrower and accepts a publication atomically.
func (s *Registrations) Create(
	ctx context.Context,
	caller appactor.Principal,
	key string,
	command CreateEndpointCommand,
) (processmanager.OperationView, error) {
	err := idempotency.ValidateKey(key)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	return retry.OnConflict(ErrConcurrentUpdate, func() (processmanager.OperationView, error) {
		now := s.clock.Now().UTC()

		borrower, err := s.actingBorrower(ctx, caller.UserID, command.BorrowerID, now)
		if err != nil {
			return processmanager.OperationView{}, err
		}

		if s.store == nil {
			return processmanager.OperationView{}, apperror.NotImplemented(
				"publication persistence is unavailable",
			)
		}

		attempt := registrationAttempt{key: key, actor: caller.UserID, borrower: borrower, now: now}

		var accepted processmanager.OperationView

		err = s.store.Transact(ctx, func(tx RegistrationTx) error {
			var acceptErr error

			accepted, acceptErr = s.accept(ctx, tx, &attempt, command)

			return acceptErr
		})
		if err != nil {
			return processmanager.OperationView{}, err
		}

		return accepted, nil
	})
}

func (s *Registrations) accept(
	ctx context.Context,
	tx RegistrationTx,
	attempt *registrationAttempt,
	command CreateEndpointCommand,
) (processmanager.OperationView, error) {
	receipt, found, err := tx.FindReceipt(ctx, attempt.actor, attempt.key)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	if found {
		return replay(&receipt, attempt.borrower, registrationRequestIdentity(command))
	}

	name, err := domain.NewPublicName(command.PublicName, s.reserved)
	if err != nil {
		return processmanager.OperationView{}, registrationError(err)
	}

	target := domain.EndpointTarget{InstanceID: command.InstanceID, Port: command.Port}

	err = target.Validate()
	if err != nil {
		return processmanager.OperationView{}, registrationError(err)
	}

	lease, err := eligibleLending(ctx, tx, attempt, command.InstanceID)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	claim, err := tx.Name(ctx, name.Name())
	if err != nil {
		return processmanager.OperationView{}, err
	}

	reserve, err := claim.CheckRegistration(lease.ID, lease.Quota, attempt.now)
	if err != nil {
		return processmanager.OperationView{}, registrationError(err)
	}

	endpointID, operationID := tx.NewID("endpoint"), tx.NewID("operation")

	endpoint, err := domain.NewEndpoint(domain.EndpointID(endpointID), name, target, operationID)
	if err != nil {
		return processmanager.OperationView{}, err
	}

	operation := registrationOperation(attempt, lease.ID, endpointID, operationID)

	err = tx.Register(ctx, &Registration{
		Name: name, Endpoint: endpoint, ReserveQuota: reserve,
	})
	if err != nil {
		return processmanager.OperationView{}, err
	}

	receipt = processmanager.Receipt{
		ActorID: attempt.actor, Key: attempt.key,
		Request: registrationRequestIdentity(command), Operation: operation,
	}
	err = tx.AddReceipt(ctx, &receipt)

	return operation, err
}

func registrationRequestIdentity(command CreateEndpointCommand) processmanager.RequestIdentity {
	return processmanager.NewRequestIdentity(
		"publication", createEndpointKind, command.BorrowerID, command.PublicName,
		command.InstanceID, strconv.Itoa(command.Port),
	)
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
