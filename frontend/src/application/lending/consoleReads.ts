import type { ApiResult } from "../api/ApiResult.ts";

export type ConsoleLendingStatus = "active" | "paused" | "terminating" | "terminated" | "none";

export interface ConsoleReads {
  readonly getLendingStatus: (borrowerId: string) => Promise<ApiResult<ConsoleLendingStatus>>;
  readonly getActionRequiredCount: () => Promise<ApiResult<number>>;
}
