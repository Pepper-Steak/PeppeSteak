package lending

import (
	"errors"
	"fmt"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
	lendingsql "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/lending/sqlc"
)

var (
	errUnknownBorrowerKind  = errors.New("unknown borrower kind")
	errUnknownLendingStatus = errors.New("unknown lending status")
)

type borrowerPersistence struct {
	kind string
	id   string
}

func restoreLending(row *lendingsql.LendingLending) (domain.Lending, error) {
	var (
		userID         domain.UserID
		organizationID domain.OrganizationID
	)

	switch row.BorrowerKind {
	case "user":
		userID = domain.UserID(row.BorrowerID)
	case "organization":
		organizationID = domain.OrganizationID(row.BorrowerID)
	default:
		return domain.Lending{}, fmt.Errorf("%w: %q", errUnknownBorrowerKind, row.BorrowerKind)
	}

	borrower, err := domain.NewBorrower(userID, organizationID)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("restore lending borrower: %w", err)
	}

	limits, err := domain.NewResources(
		int(row.CpuCores),
		int(row.MemoryMib),
		int(row.StorageGib),
		int(row.InstanceCount),
		int(row.PublicNameCount),
	)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("restore lending limits: %w", err)
	}

	parsedExpiry, err := parseTime(row.ExpiresAt)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("parse lending expiry: %w", err)
	}

	parsedStatus, err := parseStatus(row.Status)
	if err != nil {
		return domain.Lending{}, err
	}

	lending, err := domain.Restore(
		domain.ID(row.ID),
		borrower,
		parsedExpiry,
		limits,
		parsedStatus,
		int(row.Version),
	)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("restore lending: %w", err)
	}

	return lending, nil
}

func borrowerColumns(borrower domain.Borrower) borrowerPersistence {
	if borrower.UserID() != "" {
		return borrowerPersistence{kind: "user", id: string(borrower.UserID())}
	}

	return borrowerPersistence{kind: "organization", id: string(borrower.OrganizationID())}
}

func parseStatus(value string) (domain.Status, error) {
	switch value {
	case domain.Active.String():
		return domain.Active, nil
	case domain.Paused.String():
		return domain.Paused, nil
	case domain.Terminating.String():
		return domain.Terminating, nil
	case domain.Terminated.String():
		return domain.Terminated, nil
	default:
		return 0, fmt.Errorf("%w: %q", errUnknownLendingStatus, value)
	}
}

// timestampLayout は秒未満を9桁に固定した UTC の表記。文字列の順が時刻の順と一致する。
// 表の CHECK が同じ形だけを受け付ける。
const timestampLayout = "2006-01-02T15:04:05.000000000Z"

func formatTime(value time.Time) string { return value.UTC().Format(timestampLayout) }

func parseTime(value string) (time.Time, error) {
	parsedTime, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse RFC3339 time: %w", err)
	}

	return parsedTime, nil
}
