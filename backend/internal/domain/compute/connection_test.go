package compute_test

import (
	"testing"

	"github.com/Pepper-Steak/PeppeSteak/backend/internal/domain/compute"
)

func TestConnectionStatus(t *testing.T) {
	t.Parallel()

	details := compute.ConnectionDetails{
		BastionHost: "jump.example.test", BastionUser: "borrower", BastionPort: 22,
		BastionFingerprint: "SHA256:bastion", InstanceAddress: "192.0.2.10", InstanceUser: "linux",
	}
	if got := details.Status(); got != compute.HostKeyUnknown {
		t.Fatalf("missing VM key: %s", got)
	}

	details.InstanceFingerprint = "SHA256:instance"

	if got := details.Status(); got != compute.ConnectionReady {
		t.Fatalf("complete information: %s", got)
	}

	details.InstanceAddress = ""

	if got := details.Status(); got != compute.Preparing {
		t.Fatalf("address pending: %s", got)
	}

	details.InstanceAddress = "192.0.2.10"
	details.BastionFingerprint = ""

	if got := details.Status(); got != compute.Preparing {
		t.Fatalf("bastion key pending: %s", got)
	}
}
