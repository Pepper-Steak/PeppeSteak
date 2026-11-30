import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Notice } from "./Notice.tsx";
import { StatusAnnouncements } from "./StatusAnnouncements.tsx";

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

describe("Notice の取り消し", () => {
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

  it("タイマーの実行が遅れても締切を過ぎたら元に戻せない", () => {
    const onUndo = vi.fn();
    render(
      <Notice title="停止しました" tone="success" undo={{ onUndo, seconds: windowSeconds }} />,
    );
    const button = screen.getByRole("button", { name: undoName });
    vi.setSystemTime(Date.now() + windowSeconds * tick);
    act(() => button.click());
    expect(onUndo).not.toHaveBeenCalled();
    expect(screen.queryByRole("button", { name: undoName })).toBeNull();
  });

  it("残りの秒数は毎秒変わるので、読み上げの対象にしない", () => {
    render(<Notice title="停止しました" tone="success" undo={{ onUndo: vi.fn() }} />);
    expect(screen.getByText("あと 10 秒").getAttribute("aria-hidden")).toBe("true");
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
    expect(screen.getByText("あと 10 秒")).toBeDefined();
  });
});

describe("Notice の表示", () => {
  it("失敗は alert として読み上げる", () => {
    render(<Notice title="作成できませんでした" tone="error" />);
    expect(screen.getByRole("alert").textContent).toContain("作成できませんでした");
  });

  it("本文が空なら、本文の段落を出さない", () => {
    const { container } = render(
      <Notice title="公開まで最大 5 分かかります" tone="note">
        {undefined}
      </Notice>,
    );
    expect(container.querySelector("p")).toBeNull();
  });
});

describe("通知の読み上げ", () => {
  it("通知を出す前に作った読み上げ領域に、タイトルと取り消し操作を伝える", async () => {
    const { rerender } = render(<StatusAnnouncements>{undefined}</StatusAnnouncements>);
    const status = screen.getByRole("status");
    expect(status.textContent).toBe("");
    rerender(
      <StatusAnnouncements>
        <Notice title="停止しました" tone="success" undo={{ onUndo: vi.fn() }} />
      </StatusAnnouncements>,
    );
    await act(() => Promise.resolve());
    expect(screen.getByRole("status")).toBe(status);
    expect(status.textContent).toBe("停止しました。元に戻すボタンを使えます。");
    advance(1);
    expect(status.textContent).toBe("停止しました。元に戻すボタンを使えます。");
  });

  it("同時に表示した通知の内容をすべて読み上げ領域に反映する", async () => {
    render(
      <StatusAnnouncements>
        <Notice title="停止しました" tone="success" undo={{ onUndo: vi.fn() }} />
        <Notice title="貸出の期限まであと 3 日です" tone="warn" />
      </StatusAnnouncements>,
    );
    await act(() => Promise.resolve());
    expect(screen.getByRole("status").textContent).toBe(
      "停止しました。元に戻すボタンを使えます。 貸出の期限まであと 3 日です",
    );
  });
});
