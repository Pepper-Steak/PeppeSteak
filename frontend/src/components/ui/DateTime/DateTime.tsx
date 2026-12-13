import type { ReactElement } from "react";

import { type DateTimeKind, relativeTimeText } from "./relativeTimeText.ts";

const padWidth = 2;
const unknownText = "不明";

const pad = (value: number): string => String(value).padStart(padWidth, "0");

const dateText = (value: Date): string =>
  `${String(value.getFullYear())}-${pad(value.getMonth() + 1)}-${pad(value.getDate())}`;

const timeText = (value: Date): string => `${pad(value.getHours())}:${pad(value.getMinutes())}`;

const isValid = (value: Date): boolean => !Number.isNaN(value.getTime());

export type DateTimeVariant = "full" | "time";

export interface DateTimeProps {
  readonly value: Date;
  /** 相対時間の基準。画面では useNow で1分ごとに進む現在時刻を渡す。 */
  readonly now: Date;
  /** 期限まで 1 分未満のときも「あと 1 分」と出す場合は deadline を渡す。 */
  readonly kind?: DateTimeKind | undefined;
  /** time は一覧の更新時刻（`14:02`）だけに使う。 */
  readonly variant?: DateTimeVariant | undefined;
}

/**
 * `2026-10-19 13:52（10 分前）` の形で出す。年から書き、相対時間を添える。
 * 日時として読めない値は、画面を落とさずに「不明」と出す。
 */
export const DateTime = ({ value, now, kind, variant = "full" }: DateTimeProps): ReactElement => {
  if (!isValid(value)) {
    return <span>{unknownText}</span>;
  }
  if (variant === "time") {
    return <time dateTime={value.toISOString()}>{timeText(value)}</time>;
  }
  const absolute = `${dateText(value)} ${timeText(value)}`;
  if (!isValid(now)) {
    return <time dateTime={value.toISOString()}>{absolute}</time>;
  }
  return (
    <time
      dateTime={value.toISOString()}
    >{`${absolute}（${relativeTimeText(value, now, kind)}）`}</time>
  );
};
