const millisecondsPerSecond = 1000;
const secondsPerMinute = 60;
const minutesPerHour = 60;
const hoursPerDay = 24;
const millisecondsPerDay: number =
  millisecondsPerSecond * secondsPerMinute * minutesPerHour * hoursPerDay;
const soonDays = 7;
const urgentThreshold: number = millisecondsPerDay;
const soonThreshold: number = soonDays * millisecondsPerDay;

export type ExpiryStage = "normal" | "soon" | "urgent" | "expired";

/** 期限までの残り日数を画面用の段階にする。しきい値は #84 の暫定値。 */
export const expiryStage = (expiresAt: string, now: Date): ExpiryStage => {
  const remaining = new Date(expiresAt).getTime() - now.getTime();
  if (remaining < 0) {
    return "expired";
  }
  if (remaining <= urgentThreshold) {
    return "urgent";
  }
  if (remaining <= soonThreshold) {
    return "soon";
  }
  return "normal";
};
