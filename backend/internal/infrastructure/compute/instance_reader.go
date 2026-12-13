package compute

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	appcompute "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/compute"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/identity"
	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
	computesql "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/compute/sqlc"
)

var errUnknownBorrowerKind = errors.New("unknown borrower kind")

// BastionSettings は踏み台の接続情報である。インフラの値から起動時に渡す。
type BastionSettings struct {
	Host        string
	Port        int
	User        string
	Fingerprint string
}

// InstanceReader は VM 台帳を読む。確認済みの削除は台帳から外れたものとして返さない。
type InstanceReader struct {
	queries *computesql.Queries
	bastion BastionSettings
}

var _ appcompute.InstanceReader = (*InstanceReader)(nil)

// NewInstanceReader は管理 DB と踏み台の設定から読み取りを組み立てる。
func NewInstanceReader(db *sql.DB, bastion BastionSettings) *InstanceReader {
	return &InstanceReader{queries: computesql.New(db), bastion: bastion}
}

// ListInstances は借り手の VM を作成順に返す。なければ空の一覧を返す。
func (r *InstanceReader) ListInstances(
	ctx context.Context,
	borrower identity.BorrowerReference,
) ([]appcompute.InstanceView, error) {
	key := borrowerKeyOf(borrower)

	rows, err := r.queries.ListInstancesByBorrower(ctx, computesql.ListInstancesByBorrowerParams{
		BorrowerKind: key.kind,
		BorrowerID:   key.id,
	})
	if err != nil {
		return nil, fmt.Errorf("list instances: %w", err)
	}

	views := make([]appcompute.InstanceView, 0)

	for i := range rows {
		row := &rows[i]

		view, err := restoreInstance(&instanceFields{
			id: row.ID, name: row.Name, borrowerKind: row.BorrowerKind,
			borrowerID: row.BorrowerID, lendingID: row.LendingID, templateID: row.TemplateID,
			sizeID: row.SizeID, ipAddress: row.IpAddress, lifecycle: row.Lifecycle,
			desiredState: row.DesiredState, observedState: row.ObservedState,
			observedAt: row.ObservedAt, activeOperationID: row.ActiveOperationID,
			keyLookupEnabled: row.KeyLookupEnabled, createdAt: row.CreatedAt,
		})
		if err != nil {
			return nil, fmt.Errorf("restore instance: %w", err)
		}

		views = append(views, view)
	}

	return views, nil
}

// FindInstance は台帳にある VM を返す。ないか、削除が確認済みなら NotFound を返す。
func (r *InstanceReader) FindInstance(
	ctx context.Context,
	id string,
) (appcompute.InstanceView, error) {
	row, err := r.queries.FindInstance(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return appcompute.InstanceView{}, apperror.NotFound(apperror.CodeInstanceNotFound)
	}

	if err != nil {
		return appcompute.InstanceView{}, fmt.Errorf("find instance: %w", err)
	}

	view, err := restoreInstance(&instanceFields{
		id: row.ID, name: row.Name, borrowerKind: row.BorrowerKind,
		borrowerID: row.BorrowerID, lendingID: row.LendingID, templateID: row.TemplateID,
		sizeID: row.SizeID, ipAddress: row.IpAddress, lifecycle: row.Lifecycle,
		desiredState: row.DesiredState, observedState: row.ObservedState,
		observedAt: row.ObservedAt, activeOperationID: row.ActiveOperationID,
		keyLookupEnabled: row.KeyLookupEnabled, createdAt: row.CreatedAt,
	})
	if err != nil {
		return appcompute.InstanceView{}, fmt.Errorf("restore instance: %w", err)
	}

	return view, nil
}

// ReadConnection は VM の接続情報を返す。VM が起動して IP を使い始めるまでは、
// 予約しただけの IP を含めず、宛先を空にする。
func (r *InstanceReader) ReadConnection(
	ctx context.Context,
	id string,
) (domain.ConnectionDetails, error) {
	row, err := r.queries.FindInstanceConnection(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ConnectionDetails{}, apperror.NotFound(apperror.CodeInstanceNotFound)
	}

	if err != nil {
		return domain.ConnectionDetails{}, fmt.Errorf("read instance connection: %w", err)
	}

	if row.Lifecycle != domain.LifecycleAwaitingFirstBoot &&
		row.Lifecycle != domain.LifecycleReady {
		row.IpAddress = ""
	}

	return domain.ConnectionDetails{
		BastionHost:         r.bastion.Host,
		BastionPort:         r.bastion.Port,
		BastionUser:         r.bastion.User,
		BastionFingerprint:  r.bastion.Fingerprint,
		InstanceAddress:     row.IpAddress,
		InstanceUser:        row.LoginUser,
		InstanceFingerprint: row.HostKeyFingerprint,
	}, nil
}

type borrowerKey struct {
	kind, id string
}

func borrowerKeyOf(borrower identity.BorrowerReference) borrowerKey {
	if borrower.OrganizationID != "" {
		return borrowerKey{kind: identity.BorrowerKindOrganization, id: borrower.OrganizationID}
	}

	return borrowerKey{kind: identity.BorrowerKindUser, id: borrower.UserID}
}

type instanceFields struct {
	id, name, borrowerKind, borrowerID, lendingID, templateID, sizeID, ipAddress string
	lifecycle, desiredState, observedState                                       string
	observedAt                                                                   sql.NullString
	activeOperationID                                                            string
	keyLookupEnabled                                                             int64
	createdAt                                                                    string
}

func restoreInstance(fields *instanceFields) (appcompute.InstanceView, error) {
	view := appcompute.InstanceView{
		ID:                fields.id,
		Name:              fields.name,
		LendingID:         fields.lendingID,
		TemplateID:        fields.templateID,
		SizeID:            fields.sizeID,
		Borrower:          identity.BorrowerReference{UserID: "", OrganizationID: ""},
		Lifecycle:         fields.lifecycle,
		DesiredState:      fields.desiredState,
		ObservedState:     fields.observedState,
		IPAddress:         fields.ipAddress,
		ActiveOperationID: fields.activeOperationID,
		KeyLookupEnabled:  fields.keyLookupEnabled == 1,
		CreatedAt:         time.Time{},
		ObservedAt:        time.Time{},
	}

	switch fields.borrowerKind {
	case identity.BorrowerKindUser:
		view.Borrower = identity.BorrowerReference{UserID: fields.borrowerID, OrganizationID: ""}
	case identity.BorrowerKindOrganization:
		view.Borrower = identity.BorrowerReference{UserID: "", OrganizationID: fields.borrowerID}
	default:
		return appcompute.InstanceView{}, fmt.Errorf(
			"%w: %q",
			errUnknownBorrowerKind,
			fields.borrowerKind,
		)
	}

	created, err := parseTime(fields.createdAt)
	if err != nil {
		return appcompute.InstanceView{}, fmt.Errorf("parse instance created_at: %w", err)
	}

	view.CreatedAt = created

	if fields.observedAt.Valid {
		view.ObservedAt, err = parseTime(fields.observedAt.String)
		if err != nil {
			return appcompute.InstanceView{}, fmt.Errorf("parse instance observed_at: %w", err)
		}
	}

	return view, nil
}

func parseTime(value string) (time.Time, error) {
	parsedTime, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse RFC3339 time: %w", err)
	}

	return parsedTime, nil
}
