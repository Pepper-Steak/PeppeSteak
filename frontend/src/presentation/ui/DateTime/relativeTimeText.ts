const millisecondsPerMinute = 60_000;
const minutesPerHour = 60;
const millisecondsPerDay = 86_400_000;

const calendarDays = (from: Date, to: Date): number => {
  const start = new Date(from.getFullYear(), from.getMonth(), from.getDate());
  const end = new Date(to.getFullYear(), to.getMonth(), to.getDate());
  return Math.round((end.getTime() - start.getTime()) / millisecondsPerDay);
};

const pastText = (value: Date, now: Date): string => {
  const minutes = Math.max(
    1,
    Math.floor((now.getTime() - value.getTime()) / millisecondsPerMinute),
  );
  const days = calendarDays(value, now);
  if (minutes < minutesPerHour) {
    return `${String(minutes)} 分前`;
  }
  if (days === 0) {
    return `${String(Math.floor(minutes / minutesPerHour))} 時間前`;
  }
  if (days === 1) {
    return "昨日";
  }
  return `${String(days)} 日前`;
};

const futureText = (value: Date, now: Date): string => {
  const minutes = Math.max(1, Math.ceil((value.getTime() - now.getTime()) / millisecondsPerMinute));
  const days = calendarDays(now, value);
  if (minutes < minutesPerHour) {
    return `あと ${String(minutes)} 分`;
  }
  if (days === 0) {
    return `あと ${String(Math.floor(minutes / minutesPerHour))} 時間`;
  }
  if (days === 1) {
    return "明日";
  }
  return `あと ${String(days)} 日`;
};

/**
 * 相対時間。ui-guidelines.md の「日時」に従う。
 * 過去: 60 分未満は「◯ 分前」、同じ日は「◯ 時間前」、前日は「昨日」、それより前は「◯ 日前」。
 * 未来（期限など）: 「あと ◯ 分」「あと ◯ 時間」「明日」「あと ◯ 日」。
 * 出来事の時刻が 1 分未満だけ先なら、時計のずれとして扱う。
 */
export const relativeTimeText = (value: Date, now: Date, kind: DateTimeKind = "event"): string => {
  const ahead = value.getTime() - now.getTime();
  if (ahead > 0 && (kind === "deadline" || ahead >= millisecondsPerMinute)) {
    return futureText(value, now);
  }
  return pastText(value, now);
};

export type DateTimeKind = "event" | "deadline";
