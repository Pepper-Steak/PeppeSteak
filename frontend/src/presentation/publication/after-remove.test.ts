import { describe, expect, it } from "vitest";
import type { ApiResult } from "../../application/api/ApiResult.ts";
import type { PublicationActionUseCases } from "../../application/publication/publications.ts";
import { afterRemove } from "./usePublicationOperations.ts";

type Names = Awaited<ReturnType<PublicationActionUseCases["names"]>>;

const removed = { instanceId: "vm-1", port: 8080, publicName: "demo" } as const;
const unused = (): never => {
  throw new Error("呼ばれない想定");
};
const withNames = (result: Names): PublicationActionUseCases => ({
  get: unused,
  names: (): Promise<Names> => Promise.resolve(result),
  prepareCreate: unused,
  prepareRemove: unused,
});
const listed = (
  items: readonly { readonly name: string; readonly status: "held" | "in_use" }[],
): ApiResult<typeof items> => ({ data: items, kind: "success" });

describe("公開の解除後の「元に戻す」", () => {
  it("公開名が保留中なら元に戻せる", async () => {
    const result = await afterRemove(
      withNames(listed([{ name: "demo", status: "held" }])),
      "user-1",
      removed,
    );
    expect(result.undo).toStrictEqual(removed);
  });

  it.each([
    ["公開名の一覧を取得できない", { kind: "network" } as const],
    ["公開名が使用中になっている", listed([{ name: "demo", status: "in_use" }])],
    ["公開名が一覧にない", listed([{ name: "other", status: "held" }])],
  ])("%s場合は元に戻すを出さない", async (_case, names) => {
    const result = await afterRemove(withNames(names), "user-1", removed);
    expect(result.undo).toBeUndefined();
    expect(result.notice).toStrictEqual({ kind: "success", title: "公開を解除しました。" });
  });
});
