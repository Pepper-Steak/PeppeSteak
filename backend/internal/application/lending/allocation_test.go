package lending_test

import (
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/apperror"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
)

func TestAllocateVM(t *testing.T) {
	t.Parallel()

	oneVM := lending.Capacity{Cores: 1, MemoryMiB: 512, StorageGiB: 4, Instances: 1}
	host := func(id string, maintenance, unreachable bool) lending.PlacementHost {
		return lending.PlacementHost{
			ID:          id,
			Free:        lending.HostCapacity{Cores: 1, MemoryMiB: 512, StorageGiB: 4},
			Maintenance: maintenance,
			Unreachable: unreachable,
		}
	}

	for _, testCase := range []struct {
		name       string
		allocation lending.Allocation
		want       lending.Reservation
		code       string
	}{
		{
			name: "spare IP and the first eligible host",
			allocation: lending.Allocation{
				Remaining: oneVM,
				Hosts:     []lending.PlacementHost{host("down", false, true), host("kept", true, false), host("ok", false, false)},
				SpareIPs:  []string{"192.0.2.20"},
				FreeIPs:   []string{"192.0.2.10"},
			},
			want: lending.Reservation{HostID: "ok", IPAddress: "192.0.2.20", Amount: oneVM},
		},
		{
			name: "quota exceeded",
			allocation: lending.Allocation{
				Remaining: lending.Capacity{Cores: 1, MemoryMiB: 512, StorageGiB: 4, Instances: 0},
				Hosts:     []lending.PlacementHost{host("ok", false, false)},
				FreeIPs:   []string{"192.0.2.10"},
			},
			code: "lending.quota_exceeded",
		},
		{
			name: "no IP",
			allocation: lending.Allocation{
				Remaining: oneVM,
				Hosts:     []lending.PlacementHost{host("ok", false, false)},
			},
			code: "lending.no_available_ip",
		},
		{
			name: "no eligible host",
			allocation: lending.Allocation{
				Remaining: oneVM,
				Hosts:     []lending.PlacementHost{host("kept", true, false)},
				FreeIPs:   []string{"192.0.2.10"},
			},
			code: "host.insufficient_capacity",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := lending.AllocateVM(&testCase.allocation, oneVM)
			if testCase.code == "" {
				if err != nil || got != testCase.want {
					t.Fatalf("reservation = %+v, error = %v; want %+v", got, err, testCase.want)
				}

				return
			}

			problem, ok := apperror.As(err)
			if !ok || problem.Kind != apperror.KindConflict || problem.Code != testCase.code {
				t.Fatalf("error = %v, want 409 %s", err, testCase.code)
			}
		})
	}
}
