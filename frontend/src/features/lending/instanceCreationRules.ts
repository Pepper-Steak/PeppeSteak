import type { LendingStatus } from "../../api/lending.ts";

interface InstanceResourceAmount {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
}

interface InstanceResourceCapacity extends InstanceResourceAmount {
  readonly instanceCount: number;
}

type InstanceCreationBlockReason = "paused" | "ended" | "max-reached" | "no-capacity" | "no-size";

interface InstanceCreationInput {
  readonly status: LendingStatus;
  readonly limits: InstanceResourceCapacity;
  readonly usage: InstanceResourceCapacity;
  readonly size: InstanceResourceAmount | undefined;
}

const statusBlockReason = (
  status: InstanceCreationInput["status"],
): "paused" | "ended" | undefined => {
  if (status === "paused") {
    return "paused";
  }
  if (status === "terminating" || status === "terminated") {
    return "ended";
  }
  return undefined;
};

const isCapacityExceeded = (input: InstanceCreationInput): boolean => {
  if (input.size === undefined) {
    return false;
  }
  return (
    input.size.cpuCores > input.limits.cpuCores - input.usage.cpuCores ||
    input.size.memoryMiB > input.limits.memoryMiB - input.usage.memoryMiB ||
    input.size.storageGiB > input.limits.storageGiB - input.usage.storageGiB
  );
};

const instanceCreationBlockReason = (
  input: InstanceCreationInput,
): InstanceCreationBlockReason | undefined => {
  const statusReason = statusBlockReason(input.status);
  if (statusReason !== undefined) {
    return statusReason;
  }
  if (input.usage.instanceCount >= input.limits.instanceCount) {
    return "max-reached";
  }
  if (input.size === undefined) {
    return "no-size";
  }
  if (isCapacityExceeded(input)) {
    return "no-capacity";
  }
  return undefined;
};

export type {
  InstanceCreationBlockReason,
  InstanceCreationInput,
  InstanceResourceAmount,
  InstanceResourceCapacity,
};
export { instanceCreationBlockReason };
