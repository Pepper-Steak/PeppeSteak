import { describe, expect, it } from "vitest";
import { adminLendingInstancesKey, adminLendingKey, adminLendingsKey } from "../../api/lending.ts";

describe("貸出のキャッシュ", () => {
  it("貸出 ID が一覧のキーと同じ文字列でも区別する", () => {
    const id = "with-names";
    expect(adminLendingKey(id)).not.toStrictEqual(adminLendingsKey);
    expect(adminLendingInstancesKey(id)).toStrictEqual([...adminLendingKey(id), "instances"]);
  });
});
