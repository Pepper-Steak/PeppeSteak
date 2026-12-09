interface ComputeInstance {
  readonly id: string;
  readonly name: string;
  readonly borrowerId: string;
  readonly lendingId: string;
  readonly templateId: string;
  readonly sizeId: string;
  readonly ipAddress: string | undefined;
  readonly lifecycle: "creating" | "awaiting_first_boot" | "ready" | "deleting";
  readonly keyLookupEnabled: boolean;
  readonly desiredState: "running" | "stopped";
  readonly observedState: "running" | "stopped" | "unknown";
  readonly observedAt: string | null;
  readonly activeOperationId: string | undefined;
  readonly createdAt: string;
}

type InstanceLifecycle = ComputeInstance["lifecycle"];
type ObservedPowerState = ComputeInstance["observedState"];

export type { ComputeInstance, InstanceLifecycle, ObservedPowerState };
