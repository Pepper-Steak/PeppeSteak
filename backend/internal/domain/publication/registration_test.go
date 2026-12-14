package publication_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

func TestRegistrationLabelValidation(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name  string
		label string
	}{
		{name: "empty", label: ""},
		{name: "leading hyphen", label: "-demo"},
		{name: "trailing hyphen", label: "demo-"},
		{name: "uppercase", label: "Demo"},
		{name: "punycode prefix", label: "xn--demo"},
		{name: "dot", label: "demo.site"},
		{name: "too long", label: strings.Repeat("a", 64)},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := publication.NewPublicName(testCase.label, nil)
			if !errors.Is(err, publication.ErrInvalidPublicName) {
				t.Errorf("label %q: got %v, want ErrInvalidPublicName", testCase.label, err)
			}
		})
	}
}

func TestRegistrationNameClaim(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.December, 8, 0, 0, 0, 0, time.UTC)
	full := &publication.NameQuota{Limit: 1, Used: 1}
	space := &publication.NameQuota{Limit: 2, Used: 1}

	for _, testCase := range []struct {
		name, lendingID string
		status          publication.PublicNameStatus
		coolingUntil    time.Time
		quota           *publication.NameQuota
		reserve         bool
		want            error
	}{
		{name: "unclaimed", quota: space, reserve: true},
		{name: "held by this lending at its limit", status: publication.Held, lendingID: "mine", quota: full},
		{
			name: "held by another", status: publication.Held, lendingID: "other",
			quota: space, want: publication.ErrPublicNameOccupied,
		},
		{
			name: "already in use", status: publication.InUse, lendingID: "mine",
			quota: space, want: publication.ErrPublicNameOccupied,
		},
		{
			name: "still cooling", status: publication.Cooling, lendingID: "other",
			coolingUntil: now.Add(time.Second), quota: space, want: publication.ErrPublicNameOccupied,
		},
		{
			name: "cooling finished", status: publication.Cooling, lendingID: "other",
			coolingUntil: now, quota: space, reserve: true,
		},
		{
			name: "unknown cooling end", status: publication.Cooling, lendingID: "other",
			quota: space, want: publication.ErrPublicNameOccupied,
		},
		{name: "held names fill the quota", quota: full, want: publication.ErrNameQuotaExceeded},
		{name: "zero limit", quota: &publication.NameQuota{}, want: publication.ErrNameQuotaExceeded},
		{name: "unknown quota", want: publication.ErrNameQuotaUnknown},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var claim publication.NameClaim

			if testCase.status != "" {
				name, err := publication.RestorePublicName("demo", testCase.status)
				if err != nil {
					t.Fatal(err)
				}

				claim, err = publication.RestoreNameClaim(
					name,
					testCase.lendingID,
					testCase.coolingUntil,
				)
				if err != nil {
					t.Fatal(err)
				}
			}

			before := claim
			requested := mustPublicName(t, "demo")

			reserve, err := claim.Register(requested, "mine", testCase.quota, now)
			if !errors.Is(err, testCase.want) || reserve != testCase.reserve {
				t.Fatalf(
					"reserve = %t, error = %v; want %t, %v",
					reserve,
					err,
					testCase.reserve,
					testCase.want,
				)
			}

			if testCase.want == nil {
				if claim.LendingID() != "mine" || claim.PublicName().Status() != publication.InUse {
					t.Fatalf("registered claim = %+v, want the name in use by mine", claim)
				}
			} else if claim != before {
				t.Fatalf("refused registration changed the claim: %+v", claim)
			}
		})
	}
}

func TestRestoreNameClaimRejectsInvalidRecords(t *testing.T) {
	t.Parallel()

	name, err := publication.RestorePublicName("demo", publication.Held)
	if err != nil {
		t.Fatal(err)
	}

	for _, testCase := range []struct {
		caseName     string
		publicName   publication.PublicName
		lendingID    string
		coolingUntil time.Time
	}{
		{caseName: "missing name", lendingID: "original"},
		{caseName: "missing lending id", publicName: name},
		{caseName: "cooling without status", publicName: name, lendingID: "original", coolingUntil: time.Unix(1, 0)},
	} {
		t.Run(testCase.caseName, func(t *testing.T) {
			t.Parallel()

			_, err := publication.RestoreNameClaim(
				testCase.publicName,
				testCase.lendingID,
				testCase.coolingUntil,
			)
			if !errors.Is(err, publication.ErrInvalidNameClaim) {
				t.Errorf("restore %+v: got %v, want ErrInvalidNameClaim", testCase, err)
			}
		})
	}
}

func TestNewEndpointStartsUnobserved(t *testing.T) {
	t.Parallel()

	name, err := publication.NewPublicName("demo", nil)
	if err != nil {
		t.Fatal(err)
	}

	target := publication.EndpointTarget{InstanceID: "vm", Port: 65535}

	endpoint, err := publication.NewEndpoint("endpoint", name, target, "operation")
	if err != nil {
		t.Fatal(err)
	}

	state := endpoint.Snapshot()
	if state.DNS != publication.Pending || state.Route != publication.Pending ||
		state.TLS != publication.Pending || !state.ObservedAt.IsZero() ||
		state.ActiveOperationID != "operation" {
		t.Fatalf("unexpected initial state: %+v", state)
	}
}

func mustPublicName(t *testing.T, label string) publication.PublicName {
	t.Helper()

	name, err := publication.NewPublicName(label, nil)
	if err != nil {
		t.Fatal(err)
	}

	return name
}

// 確保できない依頼では、確保を変えずに ErrInvalidNameClaim を返す。
func TestRegisterRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	held, err := publication.RestorePublicName("demo", publication.Held)
	if err != nil {
		t.Fatal(err)
	}

	heldClaim, err := publication.RestoreNameClaim(held, "mine", time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	for _, testCase := range []struct {
		name      string
		claim     publication.NameClaim
		requested publication.PublicName
		lendingID string
	}{
		{name: "another label", claim: heldClaim, requested: mustPublicName(t, "other"), lendingID: "mine"},
		{name: "no lending", claim: publication.NameClaim{}, requested: mustPublicName(t, "demo"), lendingID: ""},
		{name: "name not in use", claim: publication.NameClaim{}, requested: held, lendingID: "mine"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			claim := testCase.claim
			quota := &publication.NameQuota{Limit: 2, Used: 1}

			_, registerErr := claim.Register(
				testCase.requested,
				testCase.lendingID,
				quota,
				time.Now(),
			)
			if !errors.Is(registerErr, publication.ErrInvalidNameClaim) || claim != testCase.claim {
				t.Fatalf("claim = %+v, error = %v", claim, registerErr)
			}
		})
	}
}
