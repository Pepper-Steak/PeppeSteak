import type { ReactElement } from "react";
import "./StatusPill.css";

/** ok: 使える / running: 処理中 / warn: 注意 / error: 失敗 / off: 止まっている。 */
export type StatusTone = "ok" | "running" | "warn" | "error" | "off";

export interface StatusPillProps {
  readonly tone: StatusTone;
  /** 色だけに頼らないよう、必ず言葉を出す（例: 動いています）。 */
  readonly label: string;
}

export const StatusPill = ({ tone, label }: StatusPillProps): ReactElement => (
  <span className="ps-pill" data-tone={tone}>
    <span aria-hidden="true" className="ps-pill__dot" />
    {label}
  </span>
);
