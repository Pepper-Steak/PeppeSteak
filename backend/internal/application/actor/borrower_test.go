package actor_test

import (
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/actor"
)

func TestBorrowerReference(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name     string
		ref      actor.BorrowerReference
		wantID   string
		wantKind string
		isID     string
		wantIs   bool
	}{
		{"user", actor.BorrowerReference{UserID: "alice"}, "alice", actor.BorrowerKindUser, "alice", true},
		{
			"organization",
			actor.BorrowerReference{OrganizationID: "team"},
			"team", actor.BorrowerKindOrganization, "team", true,
		},
		{"other id", actor.BorrowerReference{UserID: "alice"}, "alice", actor.BorrowerKindUser, "bob", false},
		{"empty", actor.BorrowerReference{}, "", actor.BorrowerKindUser, "", false},
		{
			"both set",
			actor.BorrowerReference{UserID: "alice", OrganizationID: "team"},
			"team", actor.BorrowerKindOrganization, "team", false,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.ref.ID(); got != testCase.wantID {
				t.Fatalf("ID() = %q, want %q", got, testCase.wantID)
			}

			if got := testCase.ref.Kind(); got != testCase.wantKind {
				t.Fatalf("Kind() = %q, want %q", got, testCase.wantKind)
			}

			if got := testCase.ref.Is(testCase.isID); got != testCase.wantIs {
				t.Fatalf("Is(%q) = %v, want %v", testCase.isID, got, testCase.wantIs)
			}
		})
	}
}
