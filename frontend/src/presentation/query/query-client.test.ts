import { describe, expect, it } from "vitest";
import type { ApiFailure } from "../../application/api/ApiResult.ts";
import { ApiQueryError } from "../api/apiErrors.ts";
import { createQueryClient } from "./queryClient.ts";

const unauthorized = 401;
const forbidden = 403;
const notFound = 404;
const internalError = 500;
const notImplemented = 501;
const unavailable = 503;

const canRetry = (failureCount: number, failure: ApiFailure): boolean => {
  const shouldRetry = createQueryClient().getDefaultOptions().queries?.retry;
  return typeof shouldRetry === "function" && shouldRetry(failureCount, new ApiQueryError(failure));
};

describe("取得の再試行", () => {
  it.each([unauthorized, forbidden, notFound, notImplemented])(
    "ステータス %i は再試行しない",
    (status) => {
      expect(canRetry(0, { kind: "unexpected", status })).toBe(false);
    },
  );

  it.each([
    { kind: "network" },
    { kind: "unexpected", status: internalError },
    { kind: "unexpected", status: unavailable },
  ] satisfies ApiFailure[])("一時的な失敗は最大2回再試行する", (failure) => {
    expect(canRetry(0, failure)).toBe(true);
    expect(canRetry(1, failure)).toBe(true);
    expect(canRetry(2, failure)).toBe(false);
  });
});
