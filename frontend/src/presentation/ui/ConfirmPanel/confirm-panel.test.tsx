import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { a11yViolations } from "../testing/a11y.ts";
import { ConfirmPanel } from "./ConfirmPanel.tsx";

afterEach(cleanup);

const facts = [
  { detail: "VM の中身", lost: true, term: "消えるもの" },
  { detail: "接続の鍵", term: "残るもの" },
] as const;

describe("ConfirmPanel", () => {
  it("段階 2 はすぐに確定できる", async () => {
    const onConfirm = vi.fn();
    const { container } = render(
      <ConfirmPanel
        confirmLabel="削除する"
        facts={facts}
        onCancel={vi.fn()}
        onConfirm={onConfirm}
        title="削除しますか"
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: "削除する" }));
    expect(onConfirm).toHaveBeenCalledOnce();
    expect(await a11yViolations(container)).toStrictEqual([]);
  });

  it("段階 3 は名前を入力するまで確定できない", async () => {
    render(
      <ConfirmPanel
        confirmLabel="終了する"
        facts={facts}
        onCancel={vi.fn()}
        onConfirm={vi.fn()}
        requireName="team-a"
        title="終了しますか"
      />,
    );
    const confirm = screen.getByRole("button", { name: "終了する" });
    expect(confirm).toHaveProperty("disabled", true);
    await userEvent.type(screen.getByLabelText("名前の確認"), "team-a");
    expect(confirm).toHaveProperty("disabled", false);
  });

  it("確認する名前が変わったら、前の入力では確定できない", async () => {
    const props = {
      confirmLabel: "終了する",
      facts,
      onCancel: vi.fn(),
      onConfirm: vi.fn(),
      title: "終了しますか",
    };
    const { rerender } = render(<ConfirmPanel {...props} requireName="team-a" />);
    await userEvent.type(screen.getByLabelText("名前の確認"), "team-a");
    rerender(<ConfirmPanel {...props} requireName="team-b" />);
    expect(screen.getByLabelText("名前の確認")).toHaveProperty("value", "");
    expect(screen.getByRole("button", { name: "終了する" })).toHaveProperty("disabled", true);
  });
});

describe("ConfirmPanel のフォーカスと見出し", () => {
  it("開くとパネルへフォーカスが移り、Esc でやめる", async () => {
    const onCancel = vi.fn();
    render(
      <ConfirmPanel
        confirmLabel="削除する"
        facts={facts}
        onCancel={onCancel}
        onConfirm={vi.fn()}
        title="削除しますか"
      />,
    );
    expect(document.activeElement).toBe(screen.getByRole("region", { name: "削除しますか" }));
    await userEvent.keyboard("{Escape}");
    expect(onCancel).toHaveBeenCalledOnce();
  });

  it("結果待ちのあいだは、やめるも Esc も受け付けない", async () => {
    const onCancel = vi.fn();
    render(
      <ConfirmPanel
        busy={true}
        confirmLabel="削除する"
        facts={facts}
        onCancel={onCancel}
        onConfirm={vi.fn()}
        title="削除しますか"
      />,
    );
    await userEvent.click(screen.getByRole("button", { name: "やめる" }));
    await userEvent.keyboard("{Escape}");
    expect(onCancel).not.toHaveBeenCalled();
  });

  it("見出しの階層は置く場所に合わせて選べる", () => {
    render(
      <ConfirmPanel
        confirmLabel="削除する"
        facts={facts}
        headingLevel={2}
        onCancel={vi.fn()}
        onConfirm={vi.fn()}
        title="削除しますか"
      />,
    );
    expect(screen.getByRole("heading", { level: 2, name: "削除しますか" })).toBeDefined();
  });
});
