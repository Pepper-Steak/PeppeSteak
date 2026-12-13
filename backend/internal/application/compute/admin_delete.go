package compute

import (
	"context"
	"time"

	appactor "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appaudit "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/audit"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/clock"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/idempotency"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/outcome"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/processmanager"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/retry"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

// AdminDelete は貸し手が終了した貸出の VM を削除する依頼の種類。
// 借り手の削除と同じ鍵と対象でも別の依頼として扱うため、Receipt の Action で区別する。
// 作られる Operation の種類は借り手の削除と同じ delete_instance。
const AdminDelete = "admin_" + domain.Delete

const (
	auditActionAdminDelete = "admin_delete_instance"
	auditReasonNormal      = "normal"
)

// AdminDeletion は貸し手が、終了した貸出に残った VM の削除を受け付けるユースケース。
//
// 受け付けるだけで、容量の解放も IP の冷却も行わない。どちらも Worker が VM の削除を確認してから
// 行う（D-46、#10）。Operation の受付と冪等性は借り手の削除と同じ Store・Receipt を使う。
type AdminDeletion struct {
	store Store
	clock clock.Clock
	audit appaudit.Logger
}

// NewAdminDeletion は削除の保存先、時計、監査の記録先を受け取る。
func NewAdminDeletion(
	store Store,
	current clock.Clock,
	audit appaudit.Logger,
) *AdminDeletion {
	return &AdminDeletion{store: store, clock: current, audit: audit}
}

// Delete は貸し手の依頼を認可し、VM を deleting にして delete_instance の Operation を受け付ける。
// 同じ鍵と同じ依頼の再送には、最初に受け付けた Operation を返し、新しく作らない。
func (s *AdminDeletion) Delete(
	ctx context.Context,
	caller appactor.Principal,
	instanceID, key string,
) (processmanager.OperationView, error) {
	var view processmanager.OperationView

	err := idempotency.ValidateKey(key)
	if err != nil {
		return view, err
	}

	var accepted bool

	err = retry.Run(ErrConcurrentUpdate, func() error {
		return s.store.Transact(ctx, func(tx Tx) error {
			var runErr error

			view, accepted, runErr = acceptAdminDelete(
				ctx,
				tx,
				caller.UserID,
				instanceID,
				key,
				s.clock.Now().UTC(),
			)

			return runErr
		})
	})
	if apperror.IsConcurrentUpdate(err) {
		return processmanager.OperationView{}, err
	}

	if err != nil {
		s.recordFailure(ctx, caller, instanceID, err)

		return processmanager.OperationView{}, err
	}

	if accepted {
		appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
			Action: auditActionAdminDelete,
			Target: instanceID,
			Result: outcome.Success(),
			Reason: auditReasonNormal,
		})
	}

	return view, nil
}

// recordFailure は貸し手以外の依頼と、削除できない状態の拒否を監査に残す。
func (s *AdminDeletion) recordFailure(
	ctx context.Context,
	caller appactor.Principal,
	instanceID string,
	err error,
) {
	problem, ok := apperror.As(err)
	if !ok {
		return
	}

	result := outcome.Rejected()

	if problem.Kind == apperror.KindForbidden {
		result = outcome.Denied()
	} else if problem.Kind != apperror.KindConflict {
		return
	}

	appaudit.RecordRequestDecision(ctx, s.audit, s.clock, caller, appaudit.Decision{
		Action: auditActionAdminDelete,
		Target: instanceID,
		Result: result,
		Reason: problem.Code,
	})
}

func acceptAdminDelete(
	ctx context.Context,
	tx Tx,
	actor string,
	instanceID, key string,
	now time.Time,
) (processmanager.OperationView, bool, error) {
	var empty processmanager.OperationView

	err := requireOwner(tx, actor)
	if err != nil {
		return empty, false, err
	}

	request := computeRequestIdentity(AdminDelete, instanceID, key, "", "", "", false)

	replay, found, err := findAdminDeleteReplay(ctx, tx, actor, key, request)
	if err != nil || found {
		return replay, false, err
	}

	state, err := requestAdminDeletion(tx, instanceID, now)
	if err != nil {
		return empty, false, err
	}

	view := acceptedOperation(Delete, actor, state.ActiveOperationID, &state, now)

	receipt := processmanager.Receipt{
		ActorID: actor, Key: key, Request: request, Operation: view,
	}
	err = tx.AddReceipt(ctx, &receipt)

	return view, err == nil, err
}

// requireOwner は、保存された役割で呼び出し元が貸し手であることを transaction の中で確かめる。
func requireOwner(tx Tx, actor string) error {
	owner, err := tx.IsOwner(actor)
	if err != nil {
		return err
	}

	if !owner {
		return apperror.New(
			apperror.KindForbidden,
			apperror.CodeAuthOwnerRequired,
			"owner role required",
		)
	}

	return nil
}

// findAdminDeleteReplay は同じ依頼キーで受け付けた削除があれば、その Operation を返す。
func findAdminDeleteReplay(
	ctx context.Context,
	tx Tx,
	actor, key string,
	request processmanager.RequestIdentity,
) (processmanager.OperationView, bool, error) {
	receipt, found, err := tx.FindReceipt(ctx, actor, key)
	if err != nil || !found {
		return processmanager.OperationView{}, false, err
	}

	err = processmanager.ValidateReplay(&receipt, request, "key belongs to another request")
	if err != nil {
		return processmanager.OperationView{}, false, err
	}

	return receipt.Operation, true, nil
}

// requestAdminDeletion は終了した貸出に残った VM の削除を受け付け、保存した状態を返す。
func requestAdminDeletion(tx Tx, instanceID string, now time.Time) (domain.Snapshot, error) {
	state, err := tx.Instance(instanceID)
	if err != nil {
		return domain.Snapshot{}, err
	}

	lease, err := tx.Lease(state.BorrowerID, state.LendingID)
	if err != nil {
		return domain.Snapshot{}, err
	}

	instance, err := domain.Restore(&state)
	if err != nil {
		return domain.Snapshot{}, err
	}

	err = instance.CheckAdminDeletion(lendingProgress(lease.Status))
	if err == nil {
		err = deleteInstance(tx, &instance, tx.NewID("operation"), now)
	}

	err = mapAdminDeleteError(err)
	if err != nil {
		return domain.Snapshot{}, err
	}

	state = instance.Snapshot()

	err = tx.Save(&state)
	if err != nil {
		return domain.Snapshot{}, err
	}

	return state, nil
}

// lendingProgress は貸出の状態を、VM の削除判断に必要な終了済みかどうかへ変換する。
func lendingProgress(status string) domain.LendingProgress {
	if lending.IsTerminatedStatus(status) {
		return domain.LendingEnded
	}

	return domain.LendingOngoing
}

func mapAdminDeleteError(err error) error {
	return apperror.Map(err, adminDeleteErrors)
}

//nolint:gochecknoglobals // immutable domain-to-API error lookup table
var adminDeleteErrors = []apperror.Mapping{
	{
		Target:  domain.ErrLendingNotTerminated,
		Kind:    apperror.KindConflict,
		Code:    "instance.lending_not_terminated",
		Field:   "",
		Message: stateConflictMessage,
	},
	{
		Target:  domain.ErrState,
		Kind:    apperror.KindConflict,
		Code:    "instance.state_conflict",
		Field:   "",
		Message: stateConflictMessage,
	},
}
