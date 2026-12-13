// biome-ignore-all lint/security/noSecrets: 合成の貸出上限と利用量を使う。
import { describe, expect, it } from "vitest";
import { instanceCreationBlockReason } from "../features/lending/instanceCreationRules.ts";

const limits = { cpuCores: 8, memoryMiB: 16_384, storageGiB: 200, instanceCount: 4 };
const usage = { cpuCores: 2, memoryMiB: 4096, storageGiB: 40, instanceCount: 1 };
const size = { cpuCores: 2, memoryMiB: 2048, storageGiB: 20 };

describe("作成可否", () => {
  it("空きに収まり、貸出中なら作成できる", () => {
    expect(instanceCreationBlockReason({ limits, size, status: "active", usage })).toBeUndefined();
  });

  it.each([
    { status: "paused", expected: "paused" },
    { status: "terminating", expected: "ended" },
    { status: "terminated", expected: "ended" },
  ] as const)("貸出状態 $status では理由を返す", ({ status, expected }) => {
    expect(instanceCreationBlockReason({ limits, size, status, usage })).toBe(expected);
  });

  it("台数上限に達したとき作成できない", () => {
    expect(
      instanceCreationBlockReason({
        limits,
        size,
        status: "active",
        usage: { ...usage, instanceCount: limits.instanceCount },
      }),
    ).toBe("max-reached");
  });

  it.each([
    { resource: "CPU", size: { cpuCores: 7, memoryMiB: 2048, storageGiB: 20 } },
    { resource: "メモリ", size: { cpuCores: 2, memoryMiB: 12_289, storageGiB: 20 } },
    { resource: "ストレージ", size: { cpuCores: 2, memoryMiB: 2048, storageGiB: 161 } },
  ])("$resourceの空き上限を超えると作成できない", ({ size: selectedSize }) => {
    expect(
      instanceCreationBlockReason({
        limits,
        size: selectedSize,
        status: "active",
        usage,
      }),
    ).toBe("no-capacity");
  });

  it("空き上限とちょうど同じサイズなら作成できる", () => {
    expect(
      instanceCreationBlockReason({
        limits,
        size: { cpuCores: 6, memoryMiB: 12_288, storageGiB: 160 },
        status: "active",
        usage,
      }),
    ).toBeUndefined();
  });

  it("サイズが未選択なら no-size を返す", () => {
    expect(
      instanceCreationBlockReason({
        limits,
        size: undefined,
        status: "active",
        usage,
      }),
    ).toBe("no-size");
  });
});
