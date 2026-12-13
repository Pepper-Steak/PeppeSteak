// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と合成の値を使う。
import { describe, expect, it } from "vitest";
import { toLendingTerms } from "../features/lending/lendingTerms.ts";

const now = new Date("2026-12-08T03:00:00Z");
const input = {
  cpuCores: "4",
  expiresOn: "2027-03-31",
  instanceCount: "4",
  memoryGiB: "8",
  publicNameCount: "0",
  storageGiB: "100",
};

describe("貸出の上限と期限", () => {
  it("メモリを MiB にし、期限をその日の終わり（日本時間）にする", () => {
    expect(toLendingTerms(input, now)).toStrictEqual({
      expiresAt: "2027-03-31T14:59:59.000Z",
      limits: {
        cpuCores: 4,
        instanceCount: 4,
        memoryMiB: 8192,
        publicNameCount: 0,
        storageGiB: 100,
      },
      valid: true,
    });
  });

  it("整数でない値、下限より小さい値、過ぎた期限を見つける", () => {
    expect(
      toLendingTerms({ ...input, cpuCores: "0", expiresOn: "2026-12-07", memoryGiB: "1.5" }, now),
    ).toStrictEqual({
      errors: { cpuCores: "invalid", expiresOn: "past", memoryGiB: "invalid" },
      valid: false,
    });
  });

  it("日付の形でない期限を見つける", () => {
    expect(toLendingTerms({ ...input, expiresOn: "3/31" }, now)).toStrictEqual({
      errors: { expiresOn: "invalid" },
      valid: false,
    });
  });

  it.each(["2027-02-30", "2027-04-31"])("存在しない日付 %s を見つける", (expiresOn) => {
    expect(toLendingTerms({ ...input, expiresOn }, now)).toStrictEqual({
      errors: { expiresOn: "invalid" },
      valid: false,
    });
  });
});
