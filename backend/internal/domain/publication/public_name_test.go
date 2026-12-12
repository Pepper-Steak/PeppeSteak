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
		name   string
		status publication.PublicNameStatus
		listed bool
	}{
		{"in use", publication.InUse, true},
		{"held", publication.Held, true},
		{"cooling", publication.Cooling, false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			name, err := publication.RestorePublicName("demo-1", testCase.status)
			if err != nil || name.Name() != "demo-1" || name.Status() != testCase.status ||
				name.ListedForBorrower() != testCase.listed {
				t.Errorf("state %q: name=%+v err=%v", testCase.status, name, err)
			}
		})
	}
}

func TestRestorePublicNameRejectsInvalidRecords(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name   string
		label  string
		status publication.PublicNameStatus
	}{
		{"empty label", "", publication.InUse},
		{"uppercase label", "Demo", publication.InUse},
		{"dot in label", "demo.example.test", publication.InUse},
		{"leading hyphen", "-demo", publication.InUse},
		{"trailing hyphen", "demo-", publication.InUse},
		{"punycode prefix", "xn--demo", publication.InUse},
		{"too long", strings.Repeat("a", 64), publication.InUse},
		{"unknown state", "demo", "unknown"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := publication.RestorePublicName(testCase.label, testCase.status)
			if !errors.Is(err, publication.ErrInvalidPublicName) {
				t.Errorf("invalid record %+v: %v", testCase, err)
			}
		})
	}
}
