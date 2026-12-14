// Package actionrequired owns the lender's action list query and its read ports.
package actionrequired

import (
	"context"
	"errors"
	"fmt"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/authorization"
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
	store   Store
	lenders authorization.Lenders
	clock   clock.Clock
	audit   appaudit.Logger
}

// NewService wires the snapshot port, the lender check, a clock and the audit log of denials.
func NewService(
	store Store,
	lenders authorization.Lenders,
	current clock.Clock,
	audit appaudit.Logger,
) *Service {
	return &Service{store: store, lenders: lenders, clock: current, audit: audit}
}

// List returns the lender's current action items.
func (s *Service) List(ctx context.Context, caller appactor.Principal) ([]ItemView, error) {
	if caller.UserID == "" {
		return nil, apperror.Unauthenticated()
	}

	var err error

	err = authorization.RequireLender(ctx, s.lenders, s.clock, s.audit, caller, "action_required")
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
// 依存先の apperror には外部の値が含まれうるため、応答に使われないよう、コードだけを記録に残す。
// それ以外の失敗は記録のために原因を包む。
func snapshotError(err error) error {
	if errors.Is(err, errUnavailable) {
		return err
	}

	problem, ok := apperror.As(err)
	if ok {
		return fmt.Errorf("%w: source answered %s", errSnapshotRead, problem.Code)
	}

	return fmt.Errorf("%w: %w", errSnapshotRead, err)
}

func unavailable() error { return errUnavailable }
