import { describe, expect, it } from "vitest";
import { publicNameIssue } from "../features/publication/publicName.ts";

const maxNameLength = 32;
const tooLong: number = maxNameLength + 1;

describe("public name rules", () => {
  it.each(["a", "1", "a-9", "a".repeat(maxNameLength)])("allows a DNS label %s", (value) => {
    expect(publicNameIssue(value)).toBeUndefined();
  });

  it.each(["My_Site", "a.", "a ", "a\n", "-abc", "abc-", "a".repeat(tooLong)])(
    "rejects %s",
    (value) => {
      expect(publicNameIssue(value)).toBe("format");
    },
  );

  it("distinguishes empty and known reserved names without guessing reservations", () => {
    expect(publicNameIssue(" ")).toBe("empty");
    expect(publicNameIssue("reserved", new Set(["reserved"]))).toBe("reserved");
    expect(publicNameIssue("reserved")).toBeUndefined();
  });
});
