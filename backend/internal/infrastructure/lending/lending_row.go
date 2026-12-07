package lending

import (
	"errors"
	"fmt"
	"time"

	domain "github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

var (
	errUnknownBorrowerKind  = errors.New("unknown borrower kind")
	errUnknownLendingStatus = errors.New("unknown lending status")
)

type borrowerPersistence struct {
	kind string
	id   string
}

func scanLending(scanner interface{ Scan(dest ...any) error }) (domain.Lending, error) {
	var (
		id, borrowerKind, borrowerID, expiresAt, status                          string
		cpuCores, memoryMiB, storageGiB, instanceCount, publicNameCount, version int
	)

	err := scanner.Scan(
		&id, &borrowerKind, &borrowerID, &expiresAt, &cpuCores, &memoryMiB,
		&storageGiB, &instanceCount, &publicNameCount, &status, &version,
	)
	if err != nil {
		return domain.Lending{}, err
	}

	var (
		userID         domain.UserID
		organizationID domain.OrganizationID
	)

	switch borrowerKind {
	case "user":
		userID = domain.UserID(borrowerID)
	case "organization":
		organizationID = domain.OrganizationID(borrowerID)
	default:
		return domain.Lending{}, fmt.Errorf("%w: %q", errUnknownBorrowerKind, borrowerKind)
	}

	borrower, err := domain.NewBorrower(userID, organizationID)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("restore lending borrower: %w", err)
	}

	limits, err := domain.NewResources(
		cpuCores,
		memoryMiB,
		storageGiB,
		instanceCount,
		publicNameCount,
	)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("restore lending limits: %w", err)
	}

	parsedExpiry, err := parseTime(expiresAt)
	if err != nil {
		return domain.Lending{}, fmt.Errorf("parse lending expiry: %w", err)
	}

	parsedStatus, err := parseStatus(status)
	if err != nil {
		return domain.Lending{}, err
	}

	lending, err := domain.Restore(
		domain.ID(id),
		borrower,
		parsedExpiry,
		limits,
		parsedStatus,
		version,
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

func formatTime(value time.Time) string { return value.UTC().Format(time.RFC3339Nano) }

func parseTime(value string) (time.Time, error) {
	parsedTime, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse RFC3339 time: %w", err)
	}

	return parsedTime, nil
}
