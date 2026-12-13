import { act, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { fakeTimersDuringTest } from "../testing/fake-timers.ts";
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

describe("通知を取り消せる期限", () => {
  it("元に戻すは決まった秒数だけ出る", () => {
    fakeTimersDuringTest();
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
    fakeTimersDuringTest();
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

  it("別の操作の通知に変わると、秒数を数え直す", () => {
    fakeTimersDuringTest();
    const { rerender } = render(
      <Notice title="web-01 を停止しました" tone="success" undo={{ onUndo: vi.fn() }} />,
    );
    advance(windowSeconds);
    rerender(<Notice title="db-01 を停止しました" tone="success" undo={{ onUndo: vi.fn() }} />);
    expect(screen.getByText("あと 10 秒")).toBeDefined();
  });
});

describe("通知の取り消しの操作", () => {
  it("残りの秒数は毎秒変わるので、読み上げの対象にしない", () => {
    fakeTimersDuringTest();
    render(<Notice title="停止しました" tone="success" undo={{ onUndo: vi.fn() }} />);
    expect(screen.getByText("あと 10 秒").getAttribute("aria-hidden")).toBe("true");
  });

  it("元に戻すは一度押すと消え、二度は呼ばない", () => {
    fakeTimersDuringTest();
    const onUndo = vi.fn();
    render(<Notice title="停止しました" tone="success" undo={{ onUndo }} />);
    act(() => {
      screen.getByRole("button", { name: undoName }).click();
    });
    expect(onUndo).toHaveBeenCalledExactlyOnceWith();
    expect(screen.queryByRole("button", { name: undoName })).toBeNull();
  });
});

describe("通知の表示", () => {
  it("失敗は alert として読み上げる", () => {
    fakeTimersDuringTest();
    render(<Notice title="作成できませんでした" tone="error" />);
    expect(screen.getByRole("alert").textContent).toContain("作成できませんでした");
  });

  it("本文が空なら、本文の段落を出さない", () => {
    fakeTimersDuringTest();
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
    fakeTimersDuringTest();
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
    fakeTimersDuringTest();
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
