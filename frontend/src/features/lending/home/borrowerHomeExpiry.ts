import type { Lending } from "../../../api/lending.ts";
import { type ExpiryStage, expiryStage } from "../expiryStage.ts";

export const borrowerHomeExpiry = (lending: Lending, now: Date): ExpiryStage | undefined => {
  if (lending.kind === "none" || (lending.status !== "active" && lending.status !== "paused")) {
    return undefined;
  }
  return expiryStage(lending.expiresAt, now);
};
