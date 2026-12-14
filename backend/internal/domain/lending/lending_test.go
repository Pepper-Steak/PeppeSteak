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
			want:     lending.ErrExpiryNotFuture,
		},
		{
			name:     "past",
			id:       valid.ID(),
			borrower: valid.Borrower(),
			expiry:   now.Add(-time.Nanosecond),
			limits:   valid.Limits(),
			want:     lending.ErrExpiryNotFuture,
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
		name    string
		status  lending.Status
		version int
	}{
		{name: "unknown status", status: lending.Status(255), version: 1},
		{name: "zero version", status: lending.Active, version: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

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
		})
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

			for _, testCase := range []struct {
				name string
				now  time.Time
			}{
				{"at expiry", loan.ExpiresAt()},
				{"after expiry", loan.ExpiresAt().Add(time.Hour)},
			} {
				t.Run(testCase.name, func(t *testing.T) {
					t.Parallel()

					err := loan.CheckAvailable(testCase.now)
					if err == nil {
						t.Fatal("expired loan available")
					}

					_, err = loan.Resume(testCase.now)
					if err == nil {
						t.Fatal("expired loan resumed")
					}

					_, err = loan.Pause(testCase.now)
					if err == nil {
						t.Fatal("expired loan paused")
					}
				})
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

	for _, testCase := range []struct {
		name  string
		usage lending.Resources
	}{
		{name: "empty usage", usage: lending.Resources{}},
		{name: "at limits", usage: loan.Limits()},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := loan.CheckUsage(testCase.usage)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestChangeExpiry(t *testing.T) {
	t.Parallel()

	original := newLending(t, lending.Active)
	now := original.ExpiresAt().Add(-time.Hour)

	for _, test := range []struct {
		name   string
		status lending.Status
		expiry time.Time
		now    time.Time
		want   error
	}{
		{name: "active future", status: lending.Active, expiry: now.Add(time.Hour), now: now},
		{name: "paused future", status: lending.Paused, expiry: now.Add(time.Hour), now: now},
		{
			name:   "expired but active can be extended",
			status: lending.Active,
			expiry: original.ExpiresAt().Add(24 * time.Hour),
			now:    original.ExpiresAt().Add(time.Hour),
		},
		{
			name:   "non UTC is normalized",
			status: lending.Active,
			expiry: now.Add(time.Hour).In(time.FixedZone("JST", 9*60*60)),
			now:    now,
		},
		{
			name:   "terminating",
			status: lending.Terminating,
			expiry: now.Add(time.Hour),
			now:    now,
			want:   lending.ErrNotModifiable,
		},
		{
			name:   "terminated",
			status: lending.Terminated,
			expiry: now.Add(time.Hour),
			now:    now,
			want:   lending.ErrNotModifiable,
		},
		{
			name:   "status is checked before expiry",
			status: lending.Terminated,
			expiry: now.Add(-time.Hour),
			now:    now,
			want:   lending.ErrNotModifiable,
		},
		{name: "past", status: lending.Active, expiry: now.Add(-time.Hour), now: now, want: lending.ErrExpiryNotFuture},
		{name: "now", status: lending.Paused, expiry: now, now: now, want: lending.ErrExpiryNotFuture},
		{name: "zero", status: lending.Active, expiry: time.Time{}, now: now, want: lending.ErrInvalidExpiry},
		{
			name:   "year beyond 9999",
			status: lending.Active,
			expiry: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
			now:    now,
			want:   lending.ErrInvalidExpiry,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			target := newLending(t, test.status)

			changed, err := target.ChangeExpiry(test.expiry, test.now)
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v, want %v", err, test.want)
			}

			if target.ExpiresAt() != original.ExpiresAt() {
				t.Fatalf("original mutated: %v", target.ExpiresAt())
			}

			if test.want != nil {
				return
			}

			if !changed.ExpiresAt().Equal(test.expiry) ||
				changed.ExpiresAt().Location() != time.UTC {
				t.Fatalf("expiresAt = %v, want %v in UTC", changed.ExpiresAt(), test.expiry)
			}

			if changed.Status() != test.status || changed.Version() != target.Version() ||
				changed.Limits() != target.Limits() || changed.ID() != target.ID() {
				t.Fatalf("unrelated fields changed: %+v", changed)
			}
		})
	}
}

func TestChangeLimits(t *testing.T) {
	t.Parallel()

	resources := func(cpu, memory, storage, instances, names int) lending.Resources {
		t.Helper()

		result, err := lending.NewResources(cpu, memory, storage, instances, names)
		if err != nil {
			t.Fatal(err)
		}

		return result
	}

	// 現在の上限は (2, 2048, 20, 2, 1)。
	newLimits := resources(4, 4096, 40, 4, 2)
	zeroNames := resources(2, 2048, 20, 2, 0)

	for _, test := range []struct {
		name   string
		status lending.Status
		limits lending.Resources
		usage  lending.Resources
		want   error
	}{
		{name: "active", status: lending.Active, limits: newLimits, usage: resources(1, 1, 1, 1, 1)},
		{name: "paused", status: lending.Paused, limits: newLimits, usage: resources(1, 1, 1, 1, 1)},
		{name: "public names may be zero", status: lending.Active, limits: zeroNames, usage: resources(0, 0, 0, 0, 0)},
		{name: "equal to usage", status: lending.Active, limits: newLimits, usage: newLimits},
		{
			name:   "shrink above usage",
			status: lending.Active,
			limits: resources(1, 1024, 10, 1, 0),
			usage:  resources(1, 1024, 10, 1, 0),
		},
		{
			name:   "terminating",
			status: lending.Terminating,
			limits: newLimits,
			usage:  resources(0, 0, 0, 0, 0),
			want:   lending.ErrNotModifiable,
		},
		{
			name:   "terminated",
			status: lending.Terminated,
			limits: newLimits,
			usage:  resources(0, 0, 0, 0, 0),
			want:   lending.ErrNotModifiable,
		},
		{
			name:   "cpu below usage",
			status: lending.Active,
			limits: newLimits,
			usage:  resources(5, 1, 1, 1, 1),
			want:   lending.ErrLimitsBelowUsage,
		},
		{
			name:   "memory below usage",
			status: lending.Active,
			limits: newLimits,
			usage:  resources(1, 4097, 1, 1, 1),
			want:   lending.ErrLimitsBelowUsage,
		},
		{
			name:   "storage below usage",
			status: lending.Paused,
			limits: newLimits,
			usage:  resources(1, 1, 41, 1, 1),
			want:   lending.ErrLimitsBelowUsage,
		},
		{
			name:   "instances below usage",
			status: lending.Active,
			limits: newLimits,
			usage:  resources(1, 1, 1, 5, 1),
			want:   lending.ErrLimitsBelowUsage,
		},
		{
			name:   "public names below usage",
			status: lending.Active,
			limits: newLimits,
			usage:  resources(1, 1, 1, 1, 3),
			want:   lending.ErrLimitsBelowUsage,
		},
		{
			name:   "invalid cpu",
			status: lending.Active,
			limits: resources(0, 1, 1, 1, 0),
			usage:  resources(0, 0, 0, 0, 0),
			want:   lending.ErrInvalidResources,
		},
		{
			name:   "zero value quota",
			status: lending.Active,
			limits: lending.Resources{},
			usage:  resources(0, 0, 0, 0, 0),
			want:   lending.ErrInvalidResources,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			target := newLending(t, test.status)
			before := target.Limits()

			changed, err := target.ChangeLimits(test.limits, test.usage)
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v, want %v", err, test.want)
			}

			if target.Limits() != before {
				t.Fatalf("original mutated: %+v", target.Limits())
			}

			if test.want != nil {
				return
			}

			if changed.Limits() != test.limits {
				t.Fatalf("limits = %+v, want %+v", changed.Limits(), test.limits)
			}

			if changed.Status() != test.status || changed.Version() != target.Version() ||
				!changed.ExpiresAt().Equal(target.ExpiresAt()) {
				t.Fatalf("unrelated fields changed: %+v", changed)
			}
		})
	}
}
