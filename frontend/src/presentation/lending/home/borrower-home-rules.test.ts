// biome-ignore-all lint/security/noSecrets: 日本語のテスト名を使う。
import { describe, expect, it } from "vitest";
import type { ConsoleLending } from "../../../application/lending/consoleReads.ts";
import { borrowerHomeExpiry } from "./borrowerHomeExpiry.ts";
import { borrowerHomeNextAction } from "./borrowerHomeNextAction.ts";

const now = new Date("2026-12-07T00:00:00.000Z");
const lending = (status: ConsoleLending["status"], expiresAt: string): ConsoleLending => ({
  expiresAt,
  kind: "present",
  limits: {
    cpuCores: 4,
    instanceCount: 2,
    memoryMiB: 4096,
    publicNameCount: 2,
    storageGiB: 40,
  },
  status,
  usage: {
    cpuCores: 1,
    instanceCount: 1,
    memoryMiB: 1024,
    publicNameCount: 0,
    storageGiB: 10,
  },
});

describe("ホームの期限表示", () => {
  it("終了済みの貸出に期限警告を出さない", () => {
    expect(borrowerHomeExpiry(lending("terminated", "2026-12-06T00:00:00.000Z"), now)).toBe(
      undefined,
    );
  });

  it("期限を過ぎた有効な貸出を期限切れとして扱う", () => {
    expect(borrowerHomeExpiry(lending("active", "2026-12-06T00:00:00.000Z"), now)).toBe("expired");
  });
});

describe("ホームの次の案内", () => {
  it("借り手が再試行できない貸し手側の失敗で再試行を案内しない", () => {
    expect(
      borrowerHomeNextAction({
        hasInstances: true,
        hasKeys: true,
        operations: [{ status: "failed", target: { id: "lending-1", type: "lending" } }],
      }),
    ).toBe("publish");
  });

  it("借り手が再試行できる VM の失敗は履歴を案内する", () => {
    expect(
      borrowerHomeNextAction({
        hasInstances: true,
        hasKeys: true,
        operations: [{ status: "waiting_for_input", target: { id: "vm-1", type: "instance" } }],
      }),
    ).toBe("retry");
  });

  it.each([
    { hasInstances: false, hasKeys: false, expected: "start" },
    { hasInstances: false, hasKeys: true, expected: "create" },
    { hasInstances: true, hasKeys: true, expected: "publish" },
  ] as const)("状態に合う次の案内を返す", ({ hasInstances, hasKeys, expected }) => {
    expect(borrowerHomeNextAction({ hasInstances, hasKeys, operations: [] })).toBe(expected);
  });
});
