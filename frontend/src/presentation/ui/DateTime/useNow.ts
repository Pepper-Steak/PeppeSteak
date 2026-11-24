import { useEffect, useState } from "react";

const minuteMilliseconds = 60_000;

const systemClock = (): Date => new Date();

/**
 * 相対時間の基準にする現在時刻。intervalMilliseconds ごと（ふつうは1分）に進む。
 * テストでは clock を差し替える。
 */
export const useNow = (
  clock: () => Date = systemClock,
  intervalMilliseconds: number = minuteMilliseconds,
): Date => {
  const [now, setNow] = useState(clock);
  useEffect(() => {
    const timer = setInterval(() => setNow(clock()), intervalMilliseconds);
    return (): void => clearInterval(timer);
  }, [clock, intervalMilliseconds]);
  return now;
};
