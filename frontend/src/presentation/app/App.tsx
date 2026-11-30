import type { ReactElement } from "react";
import type { DataRouter } from "react-router";
import { RouterProvider } from "react-router/dom";
import { StatusAnnouncements } from "../ui/Notice/StatusAnnouncements.tsx";
import "../ui/tokens/tokens.gen.css";
import "../ui/base/base.css";

export interface AppProps {
  /** main.ts で createAppRouter から作る。テストでは createMemoryRouter で差し替える。 */
  readonly router: DataRouter;
}

/** 画面全体の入口。トークンと基本の CSS をここで1回だけ読み込む。 */
export const App = ({ router }: AppProps): ReactElement => (
  <StatusAnnouncements>
    <RouterProvider router={router} />
  </StatusAnnouncements>
);
