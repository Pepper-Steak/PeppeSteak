package compute

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

// InstanceView is the read projection of the same VM state used by mutations.
type InstanceView struct {
	ID, Name, LendingID, TemplateID, SizeID string
	Borrower                                appactor.BorrowerReference
	Lifecycle, DesiredState, ObservedState  string
	IPAddress, ActiveOperationID            string
	KeyLookupEnabled                        bool
	CreatedAt, ObservedAt                   time.Time
}

// ConnectionView is the UI's read-only view of SSH connection information.
type ConnectionView struct {
	BastionHost         string
	BastionPort         int
	BastionUser         string
	BastionFingerprint  string
	InstanceAddress     string
	InstanceUser        string
	InstanceFingerprint string
	Status              string
}

// InstanceReader reads the inventory shared with VM mutations.
// Confirmed deletions are omitted from the inventory. A missing ID returns a NotFound error.
type InstanceReader interface {
	ListInstances(ctx context.Context, borrower appactor.BorrowerReference) ([]InstanceView, error)
	FindInstance(ctx context.Context, id string) (InstanceView, error)
	// ReadConnection returns the known connection details for the specified VM. The address
	// remains empty while connection information is being prepared. A reserved IP alone is
	// insufficient. An unrecorded VM host key is represented by an empty fingerprint.
	ReadConnection(ctx context.Context, id string) (domain.ConnectionDetails, error)
}

// BorrowerAccess is the subset of the identity contract needed by the VM queries.
type BorrowerAccess interface {
	ActingBorrower(
		ctx context.Context,
		userID, borrowerID string,
		now time.Time,
	) (appactor.BorrowerReference, error)
}

// InstanceQueries serves read-only requests for the logged-in borrower.
type InstanceQueries struct {
	reader InstanceReader
	access BorrowerAccess
	clock  clock.Clock
}

// NewInstanceQueries wires the inventory, identity access and time source.
func NewInstanceQueries(
	reader InstanceReader,
	access BorrowerAccess,
	current clock.Clock,
) *InstanceQueries {
	return &InstanceQueries{reader: reader, access: access, clock: current}
}

// List returns all visible instances for the selected borrower.
func (q *InstanceQueries) List(ctx context.Context, borrowerID string) ([]InstanceView, error) {
	borrower, err := q.authorize(ctx, borrowerID)
	if err != nil {
		return nil, err
	}

	if q.reader == nil {
		return nil, inventoryUnavailable()
	}

	return q.reader.ListInstances(ctx, borrower)
}

// Get returns a visible instance by ID.
func (q *InstanceQueries) Get(ctx context.Context, id string) (InstanceView, error) {
	_, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return InstanceView{}, err
	}

	if q.reader == nil {
		return InstanceView{}, inventoryUnavailable()
	}

	view, err := q.reader.FindInstance(ctx, id)
	if isNotFound(err) {
		return InstanceView{}, apperror.NotFound("instance.not_found")
	}

	if err != nil {
		return InstanceView{}, err
	}

	borrower, err := q.authorize(ctx, borrowerIDOf(view.Borrower))
	if isNotFound(err) {
		return InstanceView{}, apperror.NotFound("instance.not_found")
	}

	if err != nil {
		return InstanceView{}, err
	}

	if borrower != view.Borrower {
		return InstanceView{}, apperror.NotFound("instance.not_found")
	}

	return view, nil
}

// Connection authorizes the VM before reading its SSH connection information.
func (q *InstanceQueries) Connection(ctx context.Context, id string) (ConnectionView, error) {
	_, err := q.Get(ctx, id)
	if err != nil {
		return ConnectionView{}, err
	}

	details, err := q.reader.ReadConnection(ctx, id)
	if isNotFound(err) {
		return ConnectionView{}, apperror.NotFound("instance.not_found")
	}

	if err != nil {
		return ConnectionView{}, err
	}

	return ConnectionView{
		BastionHost:         details.BastionHost,
		BastionPort:         details.BastionPort,
		BastionUser:         details.BastionUser,
		BastionFingerprint:  details.BastionFingerprint,
		InstanceAddress:     details.InstanceAddress,
		InstanceUser:        details.InstanceUser,
		InstanceFingerprint: details.InstanceFingerprint,
		Status:              string(details.Status()),
	}, nil
}

func (q *InstanceQueries) authorize(
	ctx context.Context,
	borrowerID string,
) (appactor.BorrowerReference, error) {
	caller, err := appactor.PrincipalFromContext(ctx)
	if err != nil {
		return appactor.BorrowerReference{}, err
	}

	borrower, err := q.access.ActingBorrower(ctx, caller.UserID, borrowerID, q.clock.Now())
	if isNotFound(err) {
		return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
	}

	if err != nil {
		return appactor.BorrowerReference{}, err
	}

	if borrowerID == "" || borrowerIDOf(borrower) != borrowerID {
		return appactor.BorrowerReference{}, apperror.NotFound("borrower.not_found")
	}

	return borrower, nil
}

func borrowerIDOf(borrower appactor.BorrowerReference) string {
	if borrower.OrganizationID != "" {
		return borrower.OrganizationID
	}

	return borrower.UserID
}

func isNotFound(err error) bool {
	problem, ok := apperror.As(err)

	return ok && problem.Kind == apperror.KindNotFound
}

func inventoryUnavailable() error {
	return apperror.NotImplemented("VM inventory is unavailable")
}
