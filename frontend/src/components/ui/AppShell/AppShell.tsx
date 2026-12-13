import type { ReactElement, ReactNode } from "react";
import "./AppShell.css";

const mainId = "ps-main";
const skipLabel = "本文へ移動";

export interface AppShellProps {
  /** ふつうは NavRail。 */
  readonly nav: ReactNode;
  readonly children: ReactNode;
}

/** メニューと本文の枠。720px 以下ではメニューが上の横一列になる。 */
export const AppShell = ({ nav, children }: AppShellProps): ReactElement => (
  <div className="ps-shell">
    <a className="ps-shell__skip" href={`#${mainId}`}>
      {skipLabel}
    </a>
    {nav}
    <main className="ps-shell__main" id={mainId} tabIndex={-1}>
      {children}
    </main>
  </div>
);
