package compute

// ConnectionStatus describes the available SSH connection information.
type ConnectionStatus string

// Connection information states defined by the API contract.
const (
	Preparing       ConnectionStatus = "preparing"
	ConnectionReady ConnectionStatus = "ready"
	HostKeyUnknown  ConnectionStatus = "host_key_unknown"
)

// ConnectionDetails holds the confirmed SSH connection information for a VM.
type ConnectionDetails struct {
	BastionHost         string
	BastionPort         int
	BastionUser         string
	BastionFingerprint  string
	InstanceAddress     string
	InstanceUser        string
	InstanceFingerprint string
}

// Status describes the information returned to the UI. Actual SSH access is governed separately.
func (details *ConnectionDetails) Status() ConnectionStatus {
	if details.BastionHost == "" || details.BastionPort <= 0 || details.BastionPort > 65535 ||
		details.BastionUser == "" || details.BastionFingerprint == "" ||
		details.InstanceAddress == "" || details.InstanceUser == "" {
		return Preparing
	}

	if details.InstanceFingerprint == "" {
		return HostKeyUnknown
	}

	return ConnectionReady
}
