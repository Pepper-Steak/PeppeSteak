package lending_test

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/lending"
)

func newLending(t *testing.T, status lending.Status) lending.Lending {
	t.Helper()

	borrower, err := lending.NewBorrower("alice", "")
	if err != nil {
		t.Fatal(err)
	}

	limits, err := lending.NewResources(2, 2048, 20, 2, 1)
	if err != nil {
		t.Fatal(err)
	}

	result, err := lending.Restore(
		"loan",
		borrower,
		time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC),
		limits,
		status,
		1,
	)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func TestBorrower(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name         string
		user         lending.UserID
		organization lending.OrganizationID
		valid        bool
	}{
		{name: "user", user: "alice", valid: true},
		{name: "organization", organization: "lab", valid: true},
		{name: "neither"},
		{name: "both", user: "alice", organization: "lab"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			borrower, err := lending.NewBorrower(test.user, test.organization)
			if (err == nil) != test.valid {
				t.Fatalf("borrower = %+v, err = %v", borrower, err)
			}

			if test.valid &&
				(borrower.UserID() != test.user || borrower.OrganizationID() != test.organization || borrower.ID() == "") {
				t.Fatalf("reference changed: %+v", borrower)
			}
		})
	}
}

func TestNewAndRestore(t *testing.T) {
	t.Parallel()

	valid := newLending(t, lending.Active)

	now := valid.ExpiresAt().Add(-time.Hour)
	for _, test := range []struct {
		name     string
		id       lending.ID
		borrower lending.Borrower
		expiry   time.Time
		limits   lending.Resources
		want     error
	}{
		{name: "valid", id: valid.ID(), borrower: valid.Borrower(), expiry: valid.ExpiresAt(), limits: valid.Limits()},
		{
			name:     "empty id",
			borrower: valid.Borrower(),
			expiry:   valid.ExpiresAt(),
			limits:   valid.Limits(),
			want:     lending.ErrInvalidLending,
		},
		{
			name:   "zero borrower",
			id:     valid.ID(),
			expiry: valid.ExpiresAt(),
			limits: valid.Limits(),
			want:   lending.ErrInvalidBorrower,
		},
		{
			name:     "zero quota",
			id:       valid.ID(),
			borrower: valid.Borrower(),
			expiry:   valid.ExpiresAt(),
			want:     lending.ErrInvalidResources,
		},
		{
			name:     "boundary",
			id:       valid.ID(),
			borrower: valid.Borrower(),
			expiry:   now,
			limits:   valid.Limits(),
			want:     lending.ErrInvalidExpiry,
		},
		{
			name:     "past",
			id:       valid.ID(),
			borrower: valid.Borrower(),
			expiry:   now.Add(-time.Nanosecond),
			limits:   valid.Limits(),
			want:     lending.ErrInvalidExpiry,
		},
		{
			name:     "zero expiry",
			id:       valid.ID(),
			borrower: valid.Borrower(),
			limits:   valid.Limits(),
			want:     lending.ErrInvalidExpiry,
		},
		{
			name:     "unencodable year",
			id:       valid.ID(),
			borrower: valid.Borrower(),
			expiry:   time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
			limits:   valid.Limits(),
			want:     lending.ErrInvalidExpiry,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			created, err := lending.New(test.id, test.borrower, test.expiry, test.limits, now)
			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}

			if err == nil && (created.Version() != 1 || created.Status() != lending.Active) {
				t.Fatalf("created = %+v", created)
			}
		})
	}

	for _, test := range []struct {
		status  lending.Status
		version int
	}{
		{status: lending.Status(255), version: 1}, {status: lending.Active, version: 0},
	} {
		_, err := lending.Restore(
			valid.ID(),
			valid.Borrower(),
			valid.ExpiresAt(),
			valid.Limits(),
			test.status,
			test.version,
		)
		if !errors.Is(err, lending.ErrInvalidLending) {
			t.Fatalf("restore error = %v", err)
		}
	}
}

func TestIsOpenFor(t *testing.T) {
	t.Parallel()

	user, err := lending.NewBorrower("alice", "")
	if err != nil {
		t.Fatal(err)
	}

	otherUser, err := lending.NewBorrower("bob", "")
	if err != nil {
		t.Fatal(err)
	}

	organization, err := lending.NewBorrower("", "alice")
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name     string
		status   lending.Status
		borrower lending.Borrower
		expired  bool
		want     bool
	}{
		{name: "active", status: lending.Active, borrower: user, want: true},
		{name: "paused", status: lending.Paused, borrower: user, want: true},
		{name: "terminating", status: lending.Terminating, borrower: user, want: true},
		{name: "terminated", status: lending.Terminated, borrower: user},
		{name: "expired", status: lending.Active, borrower: user, expired: true, want: true},
		{name: "different user", status: lending.Active, borrower: otherUser},
		{name: "same id different borrower kind", status: lending.Active, borrower: organization},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			loan := newLending(t, test.status)
			if test.expired {
				var restoreErr error

				loan, restoreErr = lending.Restore(
					loan.ID(),
					loan.Borrower(),
					time.Date(
						2000,
						1,
						1,
						0,
						0,
						0,
						0,
						time.UTC,
					),
					loan.Limits(),
					test.status,
					loan.Version(),
				)
				if restoreErr != nil {
					t.Fatal(restoreErr)
				}
			}

			if got := loan.IsOpenFor(test.borrower); got != test.want {
				t.Fatalf("IsOpenFor() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestStateTransitions(t *testing.T) {
	t.Parallel()

	for _, status := range []lending.Status{lending.Active, lending.Paused, lending.Terminating, lending.Terminated} {
		for _, action := range []string{"pause", "resume", "terminate"} {
			t.Run(status.String()+"/"+action, func(t *testing.T) {
				t.Parallel()

				original := newLending(t, status)
				now := original.ExpiresAt().Add(-time.Hour)

				var (
					changed lending.Lending
					err     error
					allowed bool
					want    lending.Status
				)

				switch action {
				case "pause":
					changed, err = original.Pause(now)
					allowed, want = status == lending.Active, lending.Paused
				case "resume":
					changed, err = original.Resume(now)
					allowed, want = status == lending.Paused, lending.Active
				case "terminate":
					changed, err = original.Terminate()
					allowed, want = status == lending.Active ||
						status == lending.Paused, lending.Terminating
				default:
					t.Fatal("unknown test action")
				}

				if allowed {
					if err != nil || changed.Status() != want ||
						changed.Limits() != original.Limits() ||
						!changed.ExpiresAt().Equal(original.ExpiresAt()) {
						t.Fatalf("changed = %+v, error = %v", changed, err)
					}
				} else if !errors.Is(err, lending.ErrInvalidTransition) {
					t.Fatalf("error = %v", err)
				}

				if original.Status() != status {
					t.Fatal("original was mutated")
				}
			})
		}
	}
}

func TestDeadlineAndAvailability(t *testing.T) {
	t.Parallel()

	for _, status := range []lending.Status{lending.Active, lending.Paused, lending.Terminating, lending.Terminated} {
		t.Run(status.String(), func(t *testing.T) {
			t.Parallel()

			loan := newLending(t, status)

			err := loan.CheckAvailable(loan.ExpiresAt().Add(-time.Nanosecond))
			if (err == nil) != (status == lending.Active) {
				t.Fatalf("available = %v", err)
			}

			for _, now := range []time.Time{loan.ExpiresAt(), loan.ExpiresAt().Add(time.Hour)} {
				err = loan.CheckAvailable(now)
				if err == nil {
					t.Fatal("expired loan available")
				}

				_, err = loan.Resume(now)
				if err == nil {
					t.Fatal("expired loan resumed")
				}

				_, err = loan.Pause(now)
				if err == nil {
					t.Fatal("expired loan paused")
				}
			}
		})
	}
}

func TestResourceLimits(t *testing.T) {
	t.Parallel()

	loan := newLending(t, lending.Active)
	for index := range 5 {
		t.Run(strconv.Itoa(index), func(t *testing.T) {
			t.Parallel()

			values := []int{2, 2048, 20, 2, 1}
			values[index]++

			usage, err := lending.NewResources(
				values[0],
				values[1],
				values[2],
				values[3],
				values[4],
			)
			if err != nil {
				t.Fatal(err)
			}

			if !errors.Is(loan.CheckUsage(usage), lending.ErrQuotaExceeded) {
				t.Fatal("excess accepted")
			}

			values[index] = -1

			_, err = lending.NewResources(values[0], values[1], values[2], values[3], values[4])
			if !errors.Is(err, lending.ErrInvalidResources) {
				t.Fatalf("negative resources = %v", err)
			}

			values[index] = 0

			limits, err := lending.NewResources(
				values[0],
				values[1],
				values[2],
				values[3],
				values[4],
			)
			if err != nil {
				t.Fatal(err)
			}

			_, err = lending.New(
				"quota",
				loan.Borrower(),
				loan.ExpiresAt(),
				limits,
				loan.ExpiresAt().Add(-time.Hour),
			)
			if (err == nil) != (index == 4) {
				t.Fatalf("zero quota field %d = %v", index, err)
			}
		})
	}

	for _, usage := range []lending.Resources{{}, loan.Limits()} {
		err := loan.CheckUsage(usage)
		if err != nil {
			t.Fatal(err)
		}
	}
}
