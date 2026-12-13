// biome-ignore-all lint/security/noSecrets: 日本語のテスト名を使う。
import { describe, expect, it } from "vitest";
import { isInstanceForOwner } from "./instanceDetailTypes.ts";

describe("vm 詳細の持ち主", () => {
  it("選択中の持ち主と VM の borrower ID が一致するときだけ表示を許可する", () => {
    expect(isInstanceForOwner({ borrowerId: "organization-1" }, { id: "organization-1" })).toBe(
      true,
    );
    expect(isInstanceForOwner({ borrowerId: "organization-1" }, { id: "user-1" })).toBe(false);
  });
});
