import { describe, expect, it } from "vitest";
import { hostMemoryGiB, hostMemoryMiB } from "./hostMemory.ts";

const fullMemoryMiB = 24_576;
const fullMemoryGiB = 24;
const halfGibMib = 512;

describe("提供ホストの容量単位", () => {
  it("容量を正確に往復する", () => {
    expect(hostMemoryGiB(fullMemoryMiB)).toBe(fullMemoryGiB);
    expect(hostMemoryMiB("24")).toBe(fullMemoryMiB);
    expect(hostMemoryMiB("0.5")).toBe(halfGibMib);
    expect(hostMemoryMiB("  ")).toBeNaN();
  });
});
