import { type QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactElement } from "react";
import type { DataRouter } from "react-router";
import { RouterProvider } from "react-router/dom";
import { StatusAnnouncements } from "../ui/Notice/StatusAnnouncements.tsx";
import { type ApiUseCases, ApiUseCasesContext } from "./apiUseCasesContext.ts";
import { ManualMockControls } from "./ManualMockControls.tsx";
// トークンの font-sans・font-mono が指す書体。CSP が font-src 'self' のため、外部 CDN ではなく自前で配る。
// 太さはトークンの文字の役割で使うもの（本文 400、強調 500、見出し 700、コード 400）だけを読み込む。
import "@fontsource/ibm-plex-sans-jp/400.css";
import "@fontsource/ibm-plex-sans-jp/500.css";
import "@fontsource/ibm-plex-sans-jp/700.css";
import "@fontsource/ibm-plex-mono/400.css";
import "../ui/base/base.css";

export interface AppProps {
  readonly apiUseCases: ApiUseCases;
  readonly queryClient: QueryClient;
  /** main.ts で createAppRouter から作る。テストでは createMemoryRouter で差し替える。 */
  readonly router: DataRouter;
}

/** 画面全体の入口。トークンと基本の CSS をここで1回だけ読み込む。 */
export const App = ({ apiUseCases, queryClient, router }: AppProps): ReactElement => (
  <QueryClientProvider client={queryClient}>
    <ApiUseCasesContext value={apiUseCases}>
      <StatusAnnouncements>
        <RouterProvider router={router} />
        {import.meta.env.MODE === "mock" && <ManualMockControls />}
      </StatusAnnouncements>
    </ApiUseCasesContext>
  </QueryClientProvider>
);
