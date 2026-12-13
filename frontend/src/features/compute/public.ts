import { hostStatusPresentation as _hostStatusPresentation } from "./hostStatus.ts";
import {
  instanceStatusLabel as _instanceStatusLabel,
  instanceStatusTone as _instanceStatusTone,
} from "./instanceLabels.ts";
import type {
  ComputeInstance as _ComputeInstance,
  InstanceSize as _InstanceSize,
} from "./instances.ts";
import { compute as importedCompute } from "./instances.ts";

export type ComputeInstance = _ComputeInstance;
export type InstanceSize = _InstanceSize;
export const hostStatusPresentation: typeof _hostStatusPresentation = _hostStatusPresentation;
export const instanceStatusLabel: typeof _instanceStatusLabel = _instanceStatusLabel;
export const instanceStatusTone: typeof _instanceStatusTone = _instanceStatusTone;

export const compute: typeof importedCompute = importedCompute;
