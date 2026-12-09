// biome-ignore-all lint/security/noSecrets: UI に見せる文言で、秘密情報ではない。
import { describe, expect, it } from "vitest";
import { problemMessage } from "../presentation/api/apiErrors.ts";

describe("エラーコードの説明", () => {
  it("最後の組織の管理者を外すときの説明を具体的にする", () => {
    expect(problemMessage("organization.last_admin")).toBe(
      "組織の管理者が 1 人だけのときは、その人を外すことも、管理者から解除することもできません。",
    );
  });
});
