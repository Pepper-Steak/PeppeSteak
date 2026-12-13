import type { Lending } from "../../api/lending.ts";
import type { InstanceSize } from "../compute/public.ts";
import {
  type InstanceCreationBlockReason,
  instanceCreationBlockReason,
} from "./instanceCreationRules.ts";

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
