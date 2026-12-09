import { expiryStage } from "../../domain/lending/expiryStage.ts";

export const calculateExpiryStage = (
  expiresAt: string,
  now: Date,
): ReturnType<typeof expiryStage> => expiryStage(expiresAt, now);

export type { ExpiryStage } from "../../domain/lending/expiryStage.ts";
