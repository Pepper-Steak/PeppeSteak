import { useEffect, useEffectEvent, useState } from "react";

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
  const tick = useEffectEvent(() => setNow(clock()));
  useEffect(() => {
    const timer = setInterval(() => tick(), intervalMilliseconds);
    return (): void => clearInterval(timer);
  }, [intervalMilliseconds]);
  return now;
};
