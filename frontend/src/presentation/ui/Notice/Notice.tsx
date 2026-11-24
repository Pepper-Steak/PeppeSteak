import { type ReactElement, type ReactNode, useEffect, useState } from "react";
import "./Notice.css";

const defaultUndoSeconds = 10;
const defaultUndoLabel = "元に戻す";
const tickMilliseconds = 1000;

const useCountdown = (seconds: number): number => {
  const [left, setLeft] = useState(seconds);
  useEffect(() => {
    if (left <= 0) {
      return;
    }
    const timer = setTimeout(() => setLeft(left - 1), tickMilliseconds);
    return (): void => clearTimeout(timer);
  }, [left]);
  return left;
};

const hasContent = (node: ReactNode): boolean =>
  node !== undefined && node !== null && node !== false && node !== "";

/** 押すか時間が切れると消える。残りの秒数は毎秒変わるので、読み上げには出さない。 */
const Undo = ({ undo }: { readonly undo: NoticeUndo }): ReactElement | null => {
  const left = useCountdown(undo.seconds ?? defaultUndoSeconds);
  const [used, setUsed] = useState(false);
  if (used || left <= 0) {
    return null;
  }
  const handleUndo = (): void => {
    setUsed(true);
    undo.onUndo();
  };
  return (
    <>
      <span aria-hidden="true" className="ps-notice__window">{`あと ${String(left)} 秒`}</span>
      <button className="ps-notice__undo" onClick={handleUndo} type="button">
        {undo.label ?? defaultUndoLabel}
      </button>
    </>
  );
};

const roleFor = (tone: NoticeTone): "alert" | "status" => {
  if (tone === "error") {
    return "alert";
  }
  return "status";
};

/**
 * - success: 操作が終わった。黒い帯。取り消せるなら undo を付ける。
 * - error: 失敗した。何が起きたか・次にどうするかを書く。
 * - warn: このままだと困る（期限が近い、空きが少ない）。
 * - note: 補足。
 */
export type NoticeTone = "success" | "error" | "warn" | "note";

export interface NoticeUndo {
  readonly onUndo: () => void;
  readonly label?: string | undefined;
  /** 取り消せる時間。ふつうは 10 秒。 */
  readonly seconds?: number | undefined;
}

export interface NoticeProps {
  readonly tone: NoticeTone;
  readonly title: string;
  readonly children?: ReactNode | undefined;
  /** 次の一歩（例: 次は VM を作成）や、やり直しのボタン。 */
  readonly actions?: ReactNode | undefined;
  /**
   * 「元に戻す」と残りの秒数。title が変わると数え直す。
   * 同じ title で続けて出すときは、Notice に操作ごとの key を付けて数え直させる。
   */
  readonly undo?: NoticeUndo | undefined;
}

export const Notice = ({ tone, title, children, actions, undo }: NoticeProps): ReactElement => (
  <div className="ps-notice" data-tone={tone} role={roleFor(tone)}>
    <span className="ps-notice__title">{title}</span>
    <div className="ps-notice__actions">
      {actions}
      {undo !== undefined && <Undo key={title} undo={undo} />}
    </div>
    {hasContent(children) && <p className="ps-notice__body">{children}</p>}
  </div>
);
