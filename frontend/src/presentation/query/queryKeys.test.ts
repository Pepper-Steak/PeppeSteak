import { describe, expect, it } from "vitest";
import { apiErrorRoute } from "../api/apiErrorRoute.ts";
import { ApiQueryError } from "../api/apiErrors.ts";
import { createQueryClient } from "./queryClient.ts";
import { itemQueryKey, ownerQueryKey } from "./queryKeys.ts";

const unauthorized = 401;
const forbidden = 403;
const notFound = 404;

describe("持ち主ごとのキャッシュと取得の再試行", () => {
  it("同じ識別子でも個人と組織、一覧と詳細を区別する", () => {
    const user = { id: "one", kind: "user" } as const;
    const organization = { id: "one", kind: "organization" } as const;
    const list = ownerQueryKey("compute", user, "instances");
    const detail = itemQueryKey("compute", user, "instances", "vm-1");
    expect(list).toStrictEqual(["compute", "user", "one", "instances"]);
    expect(detail).toStrictEqual([...list, "vm-1"]);
    expect(ownerQueryKey("compute", organization, "instances")).not.toStrictEqual(list);
  });

  it.each([
    [unauthorized, { state: { returnTo: "/instances" }, to: "/login" }],
    [forbidden, { state: { kind: "forbidden" }, to: "/error" }],
    [notFound, { state: { kind: "notfound" }, to: "/error" }],
  ] as const)("ステータス %i を所定の画面に振り分け、再試行しない", (status, destination) => {
    const failure = { kind: "unexpected", status } as const;
    expect(apiErrorRoute(failure, "/instances")).toStrictEqual(destination);
    const shouldRetry = createQueryClient().getDefaultOptions().queries?.retry;
    expect(typeof shouldRetry === "function" && shouldRetry(0, new ApiQueryError(failure))).toBe(
      false,
    );
  });
});
