import type { Lending } from "../../../application/lending/consoleReads.ts";
import { calculateExpiryStage, type ExpiryStage } from "../../../application/lending/expiry.ts";

export const borrowerHomeExpiry = (lending: Lending, now: Date): ExpiryStage | undefined => {
  if (lending.kind === "none" || (lending.status !== "active" && lending.status !== "paused")) {
    return undefined;
  }
  return calculateExpiryStage(lending.expiresAt, now);
};
