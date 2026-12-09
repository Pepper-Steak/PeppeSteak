import type { ComputeInstance } from "../application/compute/instances.ts";

export type InstanceLifecycleLabel = "作成中" | "初回起動待ち" | "削除中" | "利用可能";
export type InstancePowerLabel = "稼働中" | "停止中" | "不明";
export type InstanceStatusTone = "ok" | "off" | "running" | "warn";

export const instanceLifecycleLabel = (
  lifecycle: ComputeInstance["lifecycle"],
): InstanceLifecycleLabel => {
  if (lifecycle === "creating") {
    return "作成中";
  }
  if (lifecycle === "awaiting_first_boot") {
    return "初回起動待ち";
  }
  if (lifecycle === "deleting") {
    return "削除中";
  }
  return "利用可能";
};

export const instanceLifecycleTone = (
  lifecycle: ComputeInstance["lifecycle"],
): "ok" | "running" => {
  if (lifecycle === "ready") {
    return "ok";
  }
  return "running";
};

export const instancePowerLabel = (state: ComputeInstance["observedState"]): InstancePowerLabel => {
  if (state === "running") {
    return "稼働中";
  }
  if (state === "stopped") {
    return "停止中";
  }
  return "不明";
};

export const instancePowerTone = (
  state: ComputeInstance["observedState"],
): "ok" | "off" | "warn" => {
  if (state === "running") {
    return "ok";
  }
  if (state === "stopped") {
    return "off";
  }
  return "warn";
};

export type InstanceStatusLabel = InstanceLifecycleLabel | InstancePowerLabel;

export const instanceStatusLabel = (instance: ComputeInstance): InstanceStatusLabel => {
  if (instance.lifecycle !== "ready") {
    return instanceLifecycleLabel(instance.lifecycle);
  }
  return instancePowerLabel(instance.observedState);
};

export const instanceStatusTone = (instance: ComputeInstance): InstanceStatusTone => {
  if (instance.lifecycle !== "ready") {
    return "running";
  }
  return instancePowerTone(instance.observedState);
};
