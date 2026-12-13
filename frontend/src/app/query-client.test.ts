import { describe, expect, it } from "vitest";
import { ApiQueryError } from "../api/apiErrors.ts";
import type { ApiFailure } from "../api/client.ts";
import { type CurrentUser, sessionOptions } from "../api/identity.ts";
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

const viewer: CurrentUser = {
  borrowers: [],
  canCreateOrganization: false,
  displayName: "Alice",
  id: "alice",
  role: "borrower",
};

describe("利用者のキャッシュ", () => {
  it.each([
    ["別の利用者になる", { ...viewer, id: "bob" }, undefined],
    ["貸し手になる", { ...viewer, role: "owner" }, undefined],
    ["表示名だけが変わる", { ...viewer, displayName: "Alice B." }, "private data"],
  ] as const)("%s場合のキャッシュを制御する", async (_case, next, expected) => {
    const client = createQueryClient();
    const session = sessionOptions();
    const privateKey = ["private-resource"] as const;
    await client.fetchQuery({ ...session, queryFn: () => Promise.resolve(viewer) });
    client.setQueryData(privateKey, "private data");
    await client.fetchQuery({ ...session, queryFn: () => Promise.resolve(next) });

    expect(client.getQueryData(privateKey)).toBe(expected);
    expect(client.getQueryData(session.queryKey)).toStrictEqual(next);
  });
});
