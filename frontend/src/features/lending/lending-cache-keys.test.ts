import { describe, expect, it } from "vitest";
import {
  adminLendingInstancesKey,
  adminLendingKey,
  borrowerInstancesKey,
  namedLendingsKey,
} from "../../api/lending.ts";

describe("貸出のキャッシュ", () => {
  it("貸出 ID が一覧のキーと同じ文字列でも区別する", () => {
    const id = "with-names";
    expect(adminLendingKey(id)).not.toStrictEqual(namedLendingsKey);
    expect(borrowerInstancesKey(id)).toStrictEqual([...adminLendingInstancesKey(id), "with-sizes"]);
  });
});
