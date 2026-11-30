import { type ReactElement, type ReactNode, useCallback, useState } from "react";
import { StatusContext } from "./statusContext.ts";

export const StatusAnnouncements = ({
  children,
}: {
  readonly children: ReactNode;
}): ReactElement => {
  const [status, setStatus] = useState({ id: 0, text: "" });
  const announce = useCallback((text: string): void => {
    setStatus((previous) => ({ id: previous.id + 1, text }));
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
