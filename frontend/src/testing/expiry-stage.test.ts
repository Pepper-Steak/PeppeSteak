// biome-ignore-all lint/security/noSecrets: 日本語のテスト名だけを使う。
import { describe, expect, it } from "vitest";
import { expiryStage } from "../features/lending/expiryStage.ts";

const millisecondsPerDay = 86_400_000;
const now = new Date("2026-12-07T00:00:00.000Z");

describe("貸出期限の段階", () => {
  it.each([
    { days: 8, expected: "normal" },
    { days: 7, expected: "soon" },
    { days: 1, expected: "urgent" },
    { days: 0, expected: "urgent" },
    { days: -1, expected: "expired" },
  ] as const)("期限まで $days 日のとき $expected", ({ days, expected }) => {
    const expiresAt = new Date(now.getTime() + days * millisecondsPerDay).toISOString();
    expect(expiryStage(expiresAt, now)).toBe(expected);
  });
});
