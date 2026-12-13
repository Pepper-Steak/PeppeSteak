import { describe, expect, it } from "vitest";
import { isOperationInProgress, type OperationStatus } from "./operation.ts";

const cases: readonly (readonly [OperationStatus, boolean])[] = [
  ["pending", true],
  ["running", true],
  ["succeeded", false],
  ["failed", false],
  ["waiting_for_input", false],
  ["canceled", false],
];

describe("処理中の操作", () => {
  it.each(cases)("状態 %s は処理中か: %s", (status, inProgress) => {
    expect(isOperationInProgress({ status })).toBe(inProgress);
  });
});
