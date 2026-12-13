import { describe, expect, it } from "vitest";
import { confirmationFacts } from "./lendingEndView.ts";

describe("貸出終了の影響", () => {
  it("取得した公開名を冷却期間の項目に出す", () => {
    const name = "test.example";
    const facts = confirmationFacts({
      id: "lending-1",
      instances: [],
      name: "借り手",
      publications: [name],
      status: "active",
    });
    expect(facts).toContainEqual({ detail: name, term: "冷却期間に入る公開名" });
  });

  it("公開名がなければ冷却期間の対象はない", () => {
    const facts = confirmationFacts({
      id: "lending-1",
      instances: [],
      name: "借り手",
      publications: [],
      status: "active",
    });
    expect(facts).toContainEqual({ detail: "対象なし", term: "冷却期間に入る公開名" });
  });
});
