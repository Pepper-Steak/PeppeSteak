// Package actionrequired owns the lender's action list query and its read ports.
package actionrequired

import (
	"context"
	"errors"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/actionrequired"
)

var (
	errSnapshotRead = errors.New("could not read action required sources")
	errUnavailable  = apperror.NotImplemented("action required data is unavailable")
)

// Store reads current observations across contexts. A source failure or missing connection
// returns an error, even when other sources are available. An empty snapshot means no findings.
// The Operation source uses shared detail IDs and saved stop timestamps (Issue #18).
// now is also the reference time for the identity source to evaluate active administrators.
type Store interface {
	Load(ctx context.Context, now time.Time) (*domain.Snapshot, error)
}

// OwnerAccess is the current role check exposed by the identity application.
type OwnerAccess interface {
	RequireOwner(ctx context.Context, caller appactor.Principal) error
}

// ItemView contains only the fields needed to display a finding.
type ItemView struct {
	ID         string
	Reason     string
	Summary    string
	Details    string
	TargetKind string
	TargetID   string
	TargetName string
	DetectedAt time.Time
}

// Service evaluates the findings after authorizing the current lender.
type Service struct {
	store  Store
	access OwnerAccess
	clock  clock.Clock
}

// NewService wires the snapshot port, identity access and a clock.
func NewService(store Store, access OwnerAccess, current clock.Clock) *Service {
	return &Service{store: store, access: access, clock: current}
}

// List returns the lender's current action items.
func (s *Service) List(ctx context.Context, caller appactor.Principal) ([]ItemView, error) {
	if caller.UserID == "" {
		return nil, apperror.Unauthenticated()
	}

	var err error

	err = s.access.RequireOwner(ctx, caller)
	if err != nil {
		return nil, err
	}

	now := s.clock.Now()

	snapshot, err := s.store.Load(ctx, now)
	if err != nil {
		return nil, snapshotError(err)
	}

	if snapshot == nil {
		return nil, unavailable()
	}

	items, err := snapshot.Items(now)
	if errors.Is(err, domain.ErrWorkerPolicyUnavailable) {
		return nil, unavailable()
	}

	if err != nil {
		return nil, err
	}

	views := make([]ItemView, 0, len(items))
	for index := range items {
		item := &items[index]
		views = append(views, ItemView{
			ID: item.ID, Reason: string(item.Reason), Summary: item.Summary, Details: item.Details,
			TargetKind: item.TargetKind, TargetID: item.Target.ID, TargetName: item.Target.Name,
			DetectedAt: item.DetectedAt,
		})
	}

	return views, nil
}

// snapshotError は未接続を 501 のまま返し、それ以外の読み取りの失敗は詳細を隠して 500 にする。
// 依存先の apperror には外部の値が含まれうるため、そのまま返さない。
func snapshotError(err error) error {
	if errors.Is(err, errUnavailable) {
		return err
	}

	return errSnapshotRead
}

func unavailable() error { return errUnavailable }
