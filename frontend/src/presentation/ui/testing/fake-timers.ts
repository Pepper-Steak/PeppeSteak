import { onTestFinished, vi } from "vitest";

/** 呼んだテストのあいだだけ偽の時計で動かし、テストが終わったら本物の時計に戻す（テスト専用）。 */
export const fakeTimersDuringTest = (): void => {
  vi.useFakeTimers();
  onTestFinished(() => {
    vi.useRealTimers();
  });
};
