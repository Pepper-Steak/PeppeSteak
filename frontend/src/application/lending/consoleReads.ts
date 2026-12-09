import type { ApiResult } from "../api/ApiResult.ts";

export type ConsoleLendingStatus = "active" | "paused" | "terminating" | "terminated" | "none";

export interface ConsoleLending {
  readonly kind: "present";
  readonly status: Exclude<ConsoleLendingStatus, "none">;
  readonly expiresAt: string;
  readonly limits: {
    readonly cpuCores: number;
    readonly memoryMiB: number;
    readonly storageGiB: number;
    readonly instanceCount: number;
    readonly publicNameCount: number;
  };
  readonly usage: {
    readonly cpuCores: number;
    readonly memoryMiB: number;
    readonly storageGiB: number;
    readonly instanceCount: number;
    readonly publicNameCount: number;
  };
}

export interface NoConsoleLending {
  readonly kind: "none";
}

export type Lending = ConsoleLending | NoConsoleLending;

export interface ConsoleReads {
  readonly getLendingStatus: (borrowerId: string) => Promise<ApiResult<ConsoleLendingStatus>>;
  readonly getLending: (
    borrowerId: string,
  ) => Promise<ApiResult<ConsoleLending | NoConsoleLending>>;
  readonly getActionRequiredCount: () => Promise<ApiResult<number>>;
}
