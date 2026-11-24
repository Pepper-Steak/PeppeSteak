import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Notice } from "./Notice.tsx";

const windowSeconds = 2;
const tick = 1000;
const undoName = "元に戻す";

const advance = (seconds: number): void => {
  for (let second = 0; second < seconds; second += 1) {
    act(() => {
      vi.advanceTimersByTime(tick);
    });
  }
};

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("Notice", () => {
  it("元に戻すは決まった秒数だけ出る", () => {
    render(
      <Notice
        title="停止しました"
        tone="success"
        undo={{ onUndo: vi.fn(), seconds: windowSeconds }}
      />,
    );
    expect(screen.getByRole("button", { name: undoName })).toBeDefined();
    advance(windowSeconds);
    expect(screen.queryByRole("button", { name: undoName })).toBeNull();
  });

  it("残りの秒数は毎秒変わるので、読み上げの対象にしない", () => {
    render(<Notice title="停止しました" tone="success" undo={{ onUndo: vi.fn() }} />);
    const status = screen.getByRole("status");
    expect(status.querySelector('[aria-hidden="true"]')?.textContent).toBe("あと 10 秒");
  });

  it("元に戻すは一度押すと消え、二度は呼ばない", () => {
    const onUndo = vi.fn();
    render(<Notice title="停止しました" tone="success" undo={{ onUndo }} />);
    act(() => {
      screen.getByRole("button", { name: undoName }).click();
    });
    expect(onUndo).toHaveBeenCalledOnce();
    expect(screen.queryByRole("button", { name: undoName })).toBeNull();
  });

  it("別の操作の通知に変わると、秒数を数え直す", () => {
    const { rerender } = render(
      <Notice title="web-01 を停止しました" tone="success" undo={{ onUndo: vi.fn() }} />,
    );
    advance(windowSeconds);
    rerender(<Notice title="db-01 を停止しました" tone="success" undo={{ onUndo: vi.fn() }} />);
    expect(screen.getByRole("status").textContent).toContain("あと 10 秒");
  });

  it("失敗は alert として読み上げる", () => {
    render(<Notice title="作成できませんでした" tone="error" />);
    expect(screen.getByRole("alert").textContent).toContain("作成できませんでした");
  });

  it("本文が空なら、本文の段落を出さない", () => {
    render(
      <Notice title="公開まで最大 5 分かかります" tone="note">
        {null}
      </Notice>,
    );
    expect(screen.getByRole("status").querySelector("p")).toBeNull();
  });
});
