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
)

const instanceColumns = `id, name, borrower_kind, borrower_id, lending_id, template_id, size_id,
	ip_address, lifecycle, desired_state, observed_state, observed_at, active_operation_id,
	key_lookup_enabled, created_at`

const connectionColumns = "ip_address, lifecycle, login_user, host_key_fingerprint"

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
	db      *sql.DB
	bastion BastionSettings
}

var _ appcompute.InstanceReader = (*InstanceReader)(nil)

// NewInstanceReader は管理 DB と踏み台の設定から読み取りを組み立てる。
func NewInstanceReader(db *sql.DB, bastion BastionSettings) *InstanceReader {
	return &InstanceReader{db: db, bastion: bastion}
}

// ListInstances は借り手の VM を作成順に返す。なければ空の一覧を返す。
func (r *InstanceReader) ListInstances(
	ctx context.Context,
	borrower identity.BorrowerReference,
) ([]appcompute.InstanceView, error) {
	key := borrowerKeyOf(borrower)
	query := "SELECT " + instanceColumns + ` FROM compute_instances
		WHERE borrower_kind = ? AND borrower_id = ? AND deleted_at IS NULL
		ORDER BY created_at, id`

	rows, err := r.db.QueryContext(ctx, query, key.kind, key.id)
	if err != nil {
		return nil, fmt.Errorf("list instances: %w", err)
	}
	defer rows.Close() //nolint:errcheck // rows.Err reports iteration failures below

	views := make([]appcompute.InstanceView, 0)

	for rows.Next() {
		view, scanErr := scanInstance(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan instance: %w", scanErr)
		}

		views = append(views, view)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("iterate instances: %w", err)
	}

	return views, nil
}

// FindInstance は台帳にある VM を返す。ないか、削除が確認済みなら NotFound を返す。
func (r *InstanceReader) FindInstance(
	ctx context.Context,
	id string,
) (appcompute.InstanceView, error) {
	query := "SELECT " + instanceColumns +
		" FROM compute_instances WHERE id = ? AND deleted_at IS NULL"

	view, err := scanInstance(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return appcompute.InstanceView{}, apperror.NotFound("instance.not_found")
	}

	if err != nil {
		return appcompute.InstanceView{}, fmt.Errorf("find instance: %w", err)
	}

	return view, nil
}

// ReadConnection は VM の接続情報を返す。VM が起動して IP を使い始めるまでは、
// 予約しただけの IP を含めず、宛先を空にする。
func (r *InstanceReader) ReadConnection(
	ctx context.Context,
	id string,
) (domain.ConnectionDetails, error) {
	query := "SELECT " + connectionColumns +
		" FROM compute_instances WHERE id = ? AND deleted_at IS NULL"

	var address, lifecycle, loginUser, fingerprint string

	err := r.db.QueryRowContext(ctx, query, id).Scan(&address, &lifecycle, &loginUser, &fingerprint)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ConnectionDetails{}, apperror.NotFound("instance.not_found")
	}

	if err != nil {
		return domain.ConnectionDetails{}, fmt.Errorf("read instance connection: %w", err)
	}

	if lifecycle != domain.LifecycleAwaitingFirstBoot && lifecycle != domain.LifecycleReady {
		address = ""
	}

	return domain.ConnectionDetails{
		BastionHost:         r.bastion.Host,
		BastionPort:         r.bastion.Port,
		BastionUser:         r.bastion.User,
		BastionFingerprint:  r.bastion.Fingerprint,
		InstanceAddress:     address,
		InstanceUser:        loginUser,
		InstanceFingerprint: fingerprint,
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

func scanInstance(scanner interface{ Scan(dest ...any) error }) (appcompute.InstanceView, error) {
	var (
		view                     appcompute.InstanceView
		borrowerKind, borrowerID string
		createdAt                string
		observedAt               sql.NullString
		keyLookupEnabled         int
	)

	err := scanner.Scan(
		&view.ID, &view.Name, &borrowerKind, &borrowerID, &view.LendingID, &view.TemplateID,
		&view.SizeID, &view.IPAddress, &view.Lifecycle, &view.DesiredState, &view.ObservedState,
		&observedAt, &view.ActiveOperationID, &keyLookupEnabled, &createdAt,
	)
	if err != nil {
		return appcompute.InstanceView{}, err
	}

	switch borrowerKind {
	case identity.BorrowerKindUser:
		view.Borrower = identity.BorrowerReference{UserID: borrowerID, OrganizationID: ""}
	case identity.BorrowerKindOrganization:
		view.Borrower = identity.BorrowerReference{UserID: "", OrganizationID: borrowerID}
	default:
		return appcompute.InstanceView{}, fmt.Errorf("%w: %q", errUnknownBorrowerKind, borrowerKind)
	}

	view.KeyLookupEnabled = keyLookupEnabled == 1

	view.CreatedAt, err = parseTime(createdAt)
	if err != nil {
		return appcompute.InstanceView{}, fmt.Errorf("parse instance created_at: %w", err)
	}

	if observedAt.Valid {
		view.ObservedAt, err = parseTime(observedAt.String)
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
