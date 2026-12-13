import { describe, expect, it } from "vitest";
import { activeRefetchIntervalMs, refetchWhile } from "./refetchWhile.ts";

const hasActive = refetchWhile((items: readonly boolean[]) => items.includes(true));

describe("処理中の間だけ取り直す", () => {
  it("まだ取得していなければ取り直さない", () => {
    expect(hasActive({ state: { data: undefined } })).toBe(false);
  });

  it("条件を満たす間は決まった間隔で取り直す", () => {
    expect(hasActive({ state: { data: [false, true] } })).toBe(activeRefetchIntervalMs);
  });

  it("条件を満たさなければ取り直さない", () => {
    expect(hasActive({ state: { data: [false] } })).toBe(false);
  });
});
