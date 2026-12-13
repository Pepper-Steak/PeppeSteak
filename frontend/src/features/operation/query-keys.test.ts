import { describe, expect, it } from "vitest";
import { itemQueryKey, ownerQueryKey } from "../../api/queryKeys.ts";

describe("持ち主ごとのキャッシュ", () => {
  it("同じ識別子でも個人と組織、一覧と詳細を区別する", () => {
    const user = { id: "one", kind: "user" } as const;
    const organization = { id: "one", kind: "organization" } as const;
    const list = ownerQueryKey("compute", user, "instances");
    const detail = itemQueryKey("compute", user, "instances", "vm-1");
    expect(list).toStrictEqual(["compute", "user", "one", "instances"]);
    expect(detail).toStrictEqual([...list, "vm-1"]);
    expect(ownerQueryKey("compute", organization, "instances")).not.toStrictEqual(list);
  });
});
