import { type ReactElement, type ReactNode, useCallback, useRef, useState } from "react";
import { StatusContext } from "./statusContext.ts";

export const StatusAnnouncements = ({
  children,
}: {
  readonly children: ReactNode;
}): ReactElement => {
  const [status, setStatus] = useState({ id: 0, text: "" });
  const pendingRef = useRef(new Set<string>());
  const announce = useCallback((text: string): void => {
    const messages = pendingRef.current;
    if (messages.size === 0) {
      // 同じ描画で表示された通知をまとめ、常設の読み上げ領域へ一度に反映する。
      queueMicrotask(() => {
        const batch = [...messages].join(" ");
        messages.clear();
        setStatus((previous) => ({ id: previous.id + 1, text: batch }));
      });
    }
    messages.add(text);
  }, []);

  return (
    <StatusContext value={announce}>
      <div className="ps-visually-hidden" role="status">
        <span key={status.id}>{status.text}</span>
      </div>
      {children}
    </StatusContext>
  );
};
