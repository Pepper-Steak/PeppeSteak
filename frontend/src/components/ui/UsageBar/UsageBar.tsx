import type { ReactElement } from "react";
import "./UsageBar.css";

/** 上限が 0 以下のときもバーを満杯として出せるよう、最大値を 0 より大きく保つ。 */
const meterMax = (used: number, limit: number): number => {
  if (limit > 0) {
    return limit;
  }
  return Math.max(used, 1);
};

export interface UsageBarProps {
  /** 例: CPU */
  readonly label: string;
  /** 近くにラベルがある表などでは、値だけを表示する。 */
  readonly compact?: boolean;
  readonly used: number;
  readonly limit: number;
  /** 例: コア、GB */
  readonly unit: string;
}

/** 上限に対する使用量。上限に達すると注意の色になる。読み上げは「6 / 8 コア」の形。 */
export const UsageBar = ({
  compact = false,
  label,
  used,
  limit,
  unit,
}: UsageBarProps): ReactElement => {
  const text = `${String(used)} / ${String(limit)} ${unit}`;
  return (
    <div className="ps-usage" data-compact={compact} data-full={used >= limit}>
      <div aria-hidden="true" className="ps-usage__head">
        {!compact && <span>{label}</span>}
        <span className="ps-usage__value">{text}</span>
      </div>
      <meter
        aria-label={label}
        aria-valuetext={text}
        className="ps-usage__track"
        max={meterMax(used, limit)}
        min={0}
        value={Math.max(used, 0)}
      >
        {text}
      </meter>
    </div>
  );
};
