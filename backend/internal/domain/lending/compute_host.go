package lending

import "time"

// HostID は提供ホストを識別する。
type HostID string

// HostResources は提供ホストの貸出容量と割当済みの量。生成後に各項目を書き換えることはできない。
type HostResources struct {
	cpuCores   int
	memoryMiB  int
	storageGiB int
}

// NewHostResources は資源量を作る。ゼロを許し、負の値を拒否する。
func NewHostResources(cpuCores, memoryMiB, storageGiB int) (HostResources, error) {
	if cpuCores < 0 || memoryMiB < 0 || storageGiB < 0 {
		return HostResources{}, ErrInvalidHostResources
	}

	return HostResources{cpuCores: cpuCores, memoryMiB: memoryMiB, storageGiB: storageGiB}, nil
}

// CPUCores は vCPU 数を返す。
func (r HostResources) CPUCores() int { return r.cpuCores }

// MemoryMiB は MiB 単位のメモリ量を返す。
func (r HostResources) MemoryMiB() int { return r.memoryMiB }

// StorageGiB は GiB 単位のディスク量を返す。
func (r HostResources) StorageGiB() int { return r.storageGiB }

// covers は全項目で r が other 以上かを返す。等しい項目は足りているとみなす。
func (r HostResources) covers(other HostResources) bool {
	return r.cpuCores >= other.cpuCores && r.memoryMiB >= other.memoryMiB &&
		r.storageGiB >= other.storageGiB
}

// HostStatus は提供ホストを配置先にできるかを表す。
type HostStatus uint8

// 提供ホストが取れる状態。
const (
	// HostOnline は Worker が Proxmox API に届いたことを確かめた。配置先にできる。
	HostOnline HostStatus = iota + 1
	// HostMaintenance は貸し手が保守中にした（D-49）。観測の結果より優先する。
	HostMaintenance
	// HostUnreachable は Proxmox API に届かない、またはまだ観測していない。
	HostUnreachable
)

// String は状態を公開 API の表記へ変換する。
func (s HostStatus) String() string {
	switch s {
	case HostOnline:
		return "online"
	case HostMaintenance:
		return "maintenance"
	case HostUnreachable:
		return "unreachable"
	default:
		return ""
	}
}

// HostObservation は Worker が最後に読んだ提供ホストの状態。管理 DB に保存された値であり、
// この集約は書き換えない。読めなかった項目は nil にする。
type HostObservation struct {
	Reachable           bool
	StorageUsagePercent *float64
	FirewallEnabled     *bool
	ObservedAt          time.Time
}

// ComputeHost は提供ホストの集約。貸出容量と保守中の状態だけを持つ。割当済みの量は
// 割当台帳が持つので、容量の変更時に引数で受け取る。変更メソッドは変更後の値を返す。
type ComputeHost struct {
	id          HostID
	name        string
	capacity    HostResources
	maintenance bool
	version     int
}

// RestoreHost は保存済みの提供ホストを検証して再構築する。
func RestoreHost(
	id HostID,
	name string,
	capacity HostResources,
	maintenance bool,
	version int,
) (ComputeHost, error) {
	if id == "" || name == "" || version < 1 {
		return ComputeHost{}, ErrInvalidHost
	}

	return ComputeHost{
		id:          id,
		name:        name,
		capacity:    capacity,
		maintenance: maintenance,
		version:     version,
	}, nil
}

// ID は提供ホストの ID を返す。
func (h ComputeHost) ID() HostID { return h.id }

// Name は表示名を返す。
func (h ComputeHost) Name() string { return h.name }

// Capacity は貸出容量を返す。
func (h ComputeHost) Capacity() HostResources { return h.capacity }

// InMaintenance は貸し手が保守中にしているかを返す。
func (h ComputeHost) InMaintenance() bool { return h.maintenance }

// Version は保存済みの版を返す。
func (h ComputeHost) Version() int { return h.version }

// ChangeCapacity は貸出容量を変える。割当済みと予約の合計をどれか1項目でも下回る容量は、
// ErrCapacityBelowAllocated で拒否する。等しい容量は受け入れる。
// allocated は、停止中や終了後の VM と作成中の予約を含む量を、同じ transaction で読んだもの。
func (h ComputeHost) ChangeCapacity(capacity, allocated HostResources) (ComputeHost, error) {
	if !capacity.covers(allocated) {
		return ComputeHost{}, ErrCapacityBelowAllocated
	}

	h.capacity = capacity

	return h, nil
}

// SetMaintenance は保守中にするか、戻す。すでに同じ状態でもエラーにしない。
func (h ComputeHost) SetMaintenance(maintenance bool) ComputeHost {
	h.maintenance = maintenance

	return h
}

// StatusFor は観測から状態を決める。保守中は観測より優先する。観測がない（nil）か、
// Proxmox API に届かなかったときは unreachable とし、届いて初めて online とする。
// 配置の判定も同じ観測から PlacementHost.Unreachable を立てて、unreachable のホストを外す。
func (h ComputeHost) StatusFor(observation *HostObservation) HostStatus {
	switch {
	case h.maintenance:
		return HostMaintenance
	case observation == nil || !observation.Reachable:
		return HostUnreachable
	default:
		return HostOnline
	}
}
