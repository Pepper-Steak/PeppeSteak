import { type ReactElement, type ReactNode, useContext, useEffect, useState } from "react";
import { StatusContext } from "./statusContext.ts";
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
const Undo = ({ undo }: { readonly undo: NoticeUndo }): ReactElement | undefined => {
  const left = useCountdown(undo.seconds ?? defaultUndoSeconds);
  const [used, setUsed] = useState(false);
  if (used || left <= 0) {
    return undefined;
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

const statusText = (title: string, undoLabel: string | undefined): string => {
  if (undoLabel === undefined) {
    return title;
  }
  return `${title}。${undoLabel}ボタンを使えます。`;
};

interface NoticeContent {
  readonly title: string;
  readonly children?: ReactNode | undefined;
  /** 次の一歩（例: 次は VM を作成）や、やり直しのボタン。 */
  readonly actions?: ReactNode | undefined;
}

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

export type NoticeProps = NoticeContent &
  (
    | {
        readonly tone: "success";
        /** title が同じ操作を続けて通知するときは、操作ごとの key を付ける。 */
        readonly undo?: NoticeUndo | undefined;
      }
    | { readonly tone: Exclude<NoticeTone, "success">; readonly undo?: undefined }
  );

export const Notice = ({ tone, title, children, actions, undo }: NoticeProps): ReactElement => {
  const announce = useContext(StatusContext);
  let undoLabel: string | undefined;
  if (undo !== undefined && (undo.seconds ?? defaultUndoSeconds) > 0) {
    undoLabel = undo.label ?? defaultUndoLabel;
  }
  useEffect(() => {
    if (tone !== "error") {
      announce?.(statusText(title, undoLabel));
    }
  }, [announce, tone, title, undoLabel]);

  let role: "alert" | undefined;
  if (tone === "error") {
    role = "alert";
  }
  return (
    <div className="ps-notice" data-tone={tone} role={role}>
      <span className="ps-notice__title">{title}</span>
      <div className="ps-notice__actions">
        {actions}
        {undo !== undefined && <Undo key={title} undo={undo} />}
      </div>
      {hasContent(children) && <p className="ps-notice__body">{children}</p>}
    </div>
  );
};
