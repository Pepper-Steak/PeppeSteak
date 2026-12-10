import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { LendingEndPresentational } from "./LendingEndPresentational.tsx";

describe("貸出終了の表示", () => {
  it("確認では失われるものと残るものを区別する", () => {
    render(
      <LendingEndPresentational
        onBack={vi.fn()}
        view={{
          busy: false,
          error: undefined,
          facts: [
            { detail: "sample-service", lost: true, term: "停止する公開サービス" },
            { detail: "sample-disk", term: "残るディスク" },
          ],
          kind: "confirm",
          name: "Test",
          onConfirm: vi.fn(),
        }}
      />,
    );
    expect(screen.getByText("停止する公開サービス").getAttribute("data-lost")).toBe("true");
    expect(screen.getByText("残るディスク").getAttribute("data-lost")).toBe("false");
  });

  it("進捗の段階と戻り先を出す", () => {
    render(
      <LendingEndPresentational
        onBack={vi.fn()}
        view={{
          detail: undefined,
          kind: "running",
          message: "終了処理中",
          onContinue: undefined,
          steps: [{ label: "VM の停止", state: "now" }],
          tone: "note",
        }}
      />,
    );
    expect(screen.getByRole("listitem").getAttribute("aria-current")).toBe("step");
    expect(screen.getByRole("button", { name: "借り手の一覧へ" })).toBeDefined();
  });
});

const running = {
  kind: "running",
  steps: [{ label: "VM の停止", state: "done" }],
} as const;

describe("貸出終了の状態ごとの表示", () => {
  it("終了できない貸出では確定の操作を出さない", () => {
    const onBack = vi.fn();
    render(
      <LendingEndPresentational
        onBack={onBack}
        view={{ kind: "unavailable", message: "この貸出はすでに終了しています。" }}
      />,
    );
    expect(screen.getByText("この貸出はすでに終了しています。")).toBeDefined();
    expect(screen.queryByRole("button", { name: "貸出を終了する" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "借り手の一覧へ" }));
    expect(onBack).toHaveBeenCalledTimes(1);
  });

  it.each([
    ["完了", { detail: undefined, message: "貸出を終了しました。", tone: "success" }, []],
    [
      "失敗",
      {
        detail: "VM の停止で止まりました: 接続できません",
        message: "終了できませんでした。",
        tone: "error",
      },
      ["VM の停止で止まりました: 接続できません"],
    ],
  ] as const)("%s の結果を出す", (_case, result, details) => {
    render(
      <LendingEndPresentational
        onBack={vi.fn()}
        view={{ ...running, ...result, onContinue: undefined }}
      />,
    );
    expect(screen.getByText(result.message)).toBeDefined();
    for (const detail of details) {
      expect(screen.getByText(detail)).toBeDefined();
    }
    expect(screen.queryByRole("button", { name: "進み具合を確認" })).toBeNull();
  });

  it("照会できないときは進み具合を確認できる", () => {
    const onContinue = vi.fn();
    render(
      <LendingEndPresentational
        onBack={vi.fn()}
        view={{
          ...running,
          detail: undefined,
          message: "現在の状況を確認できません。",
          onContinue,
          tone: "note",
        }}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "進み具合を確認" }));
    expect(onContinue).toHaveBeenCalledTimes(1);
  });
});
