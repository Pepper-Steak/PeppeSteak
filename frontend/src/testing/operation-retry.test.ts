// biome-ignore-all lint/security/noSecrets: 日本語のテスト名を使う。
import { describe, expect, it } from "vitest";
import { canRetryOperation } from "../application/operation/operation.ts";

describe("再試行の表示条件", () => {
  const lending = { id: "lending-1", type: "lending" } as const;
  const instance = { id: "vm-1", type: "instance" } as const;

  it.each(["failed", "waiting_for_input"] as const)("状態 %s で権限に従う", (status) => {
    expect(canRetryOperation({ status, target: lending }, "owner")).toBe(true);
    expect(canRetryOperation({ status, target: lending }, "borrower")).toBe(false);
    expect(canRetryOperation({ status, target: instance }, "borrower")).toBe(true);
  });

  it.each(["pending", "running", "succeeded", "canceled"] as const)(
    "状態 %s では表示しない",
    (status) => {
      expect(canRetryOperation({ status, target: instance }, "owner")).toBe(false);
    },
  );
});
