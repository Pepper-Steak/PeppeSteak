import {
  type InstanceCreationBlockReason,
  instanceCreationBlockReason,
} from "../../domain/lending/instanceCreation.ts";
import type { InstanceSize } from "../compute/instances.ts";
import type { Lending } from "./consoleReads.ts";

export type InstanceCreationIssue = "no-lending" | "no-size" | InstanceCreationBlockReason;

export interface InstanceCreationAvailability {
  readonly allowed: boolean;
  readonly issue: InstanceCreationIssue | undefined;
}

export const instanceCreationAvailability = (
  lending: Lending,
  size: InstanceSize | undefined,
): InstanceCreationAvailability => {
  if (lending.kind === "none") {
    return { allowed: false, issue: "no-lending" };
  }
  const issue = instanceCreationBlockReason({
    limits: lending.limits,
    size,
    status: lending.status,
    usage: lending.usage,
  });
  if (issue !== undefined) {
    return { allowed: false, issue };
  }
  return { allowed: true, issue: undefined };
};
