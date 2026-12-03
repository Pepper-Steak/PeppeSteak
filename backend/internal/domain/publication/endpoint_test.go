package publication_test

import (
	"errors"
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/publication"
)

func TestRestoreEndpointPreservesObservedParts(t *testing.T) {
	t.Parallel()

	state := publication.EndpointSnapshot{
		ID: "endpoint", PublicName: "demo", InstanceID: "vm", Port: 8080,
		DNS: publication.Ready, Route: publication.Pending, TLS: publication.Failed,
	}

	endpoint, err := publication.RestoreEndpoint(&state)
	if err != nil || endpoint.Snapshot() != state {
		t.Fatalf("restore = %+v, %v", endpoint, err)
	}
}

func TestRestoreEndpointRejectsInvalidObservations(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		dns, route, tls publication.EndpointPartState
		port            int
	}{
		{"", publication.Ready, publication.Ready, 8080},
		{publication.Ready, "unknown", publication.Ready, 8080},
		{publication.Pending, publication.Pending, "unknown", 8080},
		{publication.Ready, publication.Ready, publication.Ready, 0},
		{publication.Ready, publication.Ready, publication.Ready, 65536},
	} {
		state := publication.EndpointSnapshot{
			ID:         "endpoint",
			PublicName: "demo",
			InstanceID: "vm",
			Port:       testCase.port,
			DNS:        testCase.dns,
			Route:      testCase.route,
			TLS:        testCase.tls,
		}

		_, err := publication.RestoreEndpoint(&state)
		if !errors.Is(err, publication.ErrInvalidEndpoint) {
			t.Errorf("%+v: %v", testCase, err)
		}
	}
}
