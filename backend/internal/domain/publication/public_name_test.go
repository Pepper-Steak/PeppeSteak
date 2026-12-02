package publication_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

func TestPublicNameListingStates(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		status publication.PublicNameStatus
		listed bool
	}{
		{publication.InUse, true}, {publication.Held, true}, {publication.Cooling, false},
	} {
		name, err := publication.RestorePublicName("demo-1", testCase.status)
		if err != nil || name.Name() != "demo-1" || name.Status() != testCase.status ||
			name.ListedForBorrower() != testCase.listed {
			t.Errorf("state %q: name=%+v err=%v", testCase.status, name, err)
		}
	}
}

func TestRestorePublicNameRejectsInvalidRecords(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		label  string
		status publication.PublicNameStatus
	}{
		{"", publication.InUse},
		{"Demo", publication.InUse},
		{"demo.example.test", publication.InUse},
		{"-demo", publication.InUse},
		{"demo-", publication.InUse},
		{"xn--demo", publication.InUse},
		{strings.Repeat("a", 64), publication.InUse},
		{"demo", "unknown"},
	} {
		_, err := publication.RestorePublicName(testCase.label, testCase.status)
		if !errors.Is(err, publication.ErrInvalidPublicName) {
			t.Errorf("invalid record %+v: %v", testCase, err)
		}
	}
}
