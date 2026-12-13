import type { ComputeInstance as ApiComputeInstance } from "../../api/compute.ts";

type ComputeInstance = ApiComputeInstance;

type InstanceLifecycle = ComputeInstance["lifecycle"];
type ObservedPowerState = ComputeInstance["observedState"];

export type { ComputeInstance, InstanceLifecycle, ObservedPowerState };
