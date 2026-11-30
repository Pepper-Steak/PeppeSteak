import { act, cleanup, render, renderHook, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DateTime } from "./DateTime.tsx";
import { relativeTimeText } from "./relativeTimeText.ts";
import { useNow } from "./useNow.ts";

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

const now = new Date("2026-11-23T09:00");
const minute = 60_000;

describe("relativeTimeText", () => {
  it.each([
    [new Date("2026-11-23T08:50"), "10 分前"],
    [new Date("2026-11-23T06:00"), "3 時間前"],
    [new Date("2026-11-22T23:00"), "昨日"],
    [new Date("2026-11-20T09:00"), "3 日前"],
    [new Date("2026-11-23T09:00:05"), "1 分前"],
    [new Date("2026-11-23T09:01"), "あと 1 分"],
    [new Date("2026-11-23T09:30"), "あと 30 分"],
    [new Date("2026-11-24T08:00"), "明日"],
    [new Date("2026-11-30T09:00"), "あと 7 日"],
  ])("%s は %s", (value: Date, expected: string) => {
    expect(relativeTimeText(value, now)).toBe(expected);
  });
});

describe("DateTime", () => {
  it("年から書き、相対時間を添える", () => {
    const value = new Date("2026-11-23T08:50");
    render(<DateTime now={now} value={value} />);
    const time = screen.getByText("2026-11-23 08:50（10 分前）");
    expect(time.getAttribute("datetime")).toBe(value.toISOString());
  });

  it("一覧の更新時刻は時刻だけ", () => {
    render(<DateTime now={now} value={new Date("2026-11-23T08:50")} variant="time" />);
    expect(screen.getByText("08:50")).toBeDefined();
  });

  it("期限まで 1 分未満でも『あと 1 分』と出す", () => {
    render(<DateTime kind="deadline" now={now} value={new Date("2026-11-23T09:00:05")} />);
    expect(screen.getByText("2026-11-23 09:00（あと 1 分）")).toBeDefined();
  });

  it("日時として読めない値は、画面を落とさずに「不明」と出す", () => {
    render(<DateTime now={now} value={new Date("not a date")} />);
    expect(screen.getByText("不明")).toBeDefined();
  });

  it("基準の時刻が読めないときは、相対時間を添えない", () => {
    render(<DateTime now={new Date("not a date")} value={new Date("2026-11-23T08:50")} />);
    expect(screen.getByText("2026-11-23 08:50")).toBeDefined();
  });
});

describe("useNow", () => {
  it("時計の関数が変わっても更新時刻を延ばさず、最新の関数を使う", () => {
    vi.useFakeTimers();
    const second = 1000;
    const later = new Date(now.getTime() + minute);
    const { result, rerender } = renderHook(({ time }) => useNow(() => time), {
      initialProps: { time: now },
    });
    act(() => vi.advanceTimersByTime(minute - second));
    rerender({ time: later });
    expect(result.current).toBe(now);
    act(() => vi.advanceTimersByTime(second));
    expect(result.current).toBe(later);
  });

  it("決まった間隔ごとに、時計から現在時刻を読み直す", () => {
    vi.useFakeTimers();
    let current = now;
    const clock = (): Date => current;
    const { result } = renderHook(() => useNow(clock));
    expect(result.current).toBe(now);
    const later = new Date(now.getTime() + minute);
    current = later;
    act(() => {
      vi.advanceTimersByTime(minute);
    });
    expect(result.current).toBe(later);
  });
});
