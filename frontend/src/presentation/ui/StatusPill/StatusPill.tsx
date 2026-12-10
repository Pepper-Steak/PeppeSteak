import type { ReactElement } from "react";
import "./StatusPill.css";

/** ok: 使える / running: 処理中 / warn: 注意 / error: 失敗 / off: 止まっている。 */
export type StatusTone = "ok" | "running" | "warn" | "error" | "off";

export type StatusPillVariant = "pill" | "plain";

export interface StatusPillProps {
  readonly tone: StatusTone;
  /** 色だけに頼らないよう、必ず言葉を出す（例: 動いています）。 */
  readonly label: string;
  /**
   * pill: 表の中など、同じ種類が並ぶとき。
   * plain: 見出しの横に1つだけ出すときや一覧の行の目印。地を付けず、丸と文字だけにする。
   */
  readonly variant?: StatusPillVariant | undefined;
}

export const StatusPill = ({ tone, label, variant = "pill" }: StatusPillProps): ReactElement => (
  <span className="ps-pill" data-tone={tone} data-variant={variant}>
    <span aria-hidden="true" className="ps-pill__dot" />
    {label}
  </span>
);
