// biome-ignore-all lint/security/noSecrets: 日本語のテスト名で秘密情報ではない。
import { describe, expect, it } from "vitest";
import {
  lendingTermsInput,
  toLendingTermsPatch,
} from "../application/lending/lendingTermsRules.ts";

const now = new Date("2026-12-10T00:00:00Z");
const current = {
  expiresAt: "2024-06-30T15:00:00Z",
  limits: { cpuCores: 4, instanceCount: 2, memoryMiB: 1536, publicNameCount: 0, storageGiB: 20 },
};

describe("既存貸出の条件変更", () => {
  it("未変更の期限と端数のメモリはそのまま保つ", () => {
    const input = lendingTermsInput(current);
    expect(input.expiresOn).toBe("2024-07-01");
    expect(input.memoryGiB).toBe("1.5");
    expect(toLendingTermsPatch(current, input, now)).toStrictEqual({ kind: "unchanged" });
    expect(toLendingTermsPatch(current, { ...input, cpuCores: "5" }, now)).toStrictEqual({
      kind: "ready",
      patch: { limits: { ...current.limits, cpuCores: 5 } },
    });
  });

  it("期限だけを変える場合は日本時間のその日の終わりを送る", () => {
    const input = { ...lendingTermsInput(current), expiresOn: "2027-02-03" };
    expect(toLendingTermsPatch(current, input, now)).toStrictEqual({
      kind: "ready",
      patch: { expiresAt: "2027-02-03T14:59:59.000Z" },
    });
  });

  it("変更値の不存在日・過去日・上限未満を検出する", () => {
    const input = lendingTermsInput(current);
    expect(
      toLendingTermsPatch(current, { ...input, expiresOn: "2027-02-30", memoryGiB: "0" }, now),
    ).toStrictEqual({ errors: { expiresOn: "invalid", memoryGiB: "invalid" }, kind: "invalid" });
    expect(toLendingTermsPatch(current, { ...input, expiresOn: "2020-01-01" }, now)).toStrictEqual({
      errors: { expiresOn: "past" },
      kind: "invalid",
    });
  });
});
