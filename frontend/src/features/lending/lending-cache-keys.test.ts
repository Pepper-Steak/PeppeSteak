import { describe, expect, it } from "vitest";
import { lendingKeys } from "../../api/lending.ts";

describe("貸出のキャッシュ", () => {
  it("貸出 ID が一覧のキーと同じ文字列でも区別する", () => {
    const id = "with-names";
    expect(lendingKeys.adminDetail(id)).not.toStrictEqual(lendingKeys.adminList);
    expect(lendingKeys.adminInstances(id)).toStrictEqual([
      ...lendingKeys.adminDetail(id),
      "instances",
    ]);
  });
});
