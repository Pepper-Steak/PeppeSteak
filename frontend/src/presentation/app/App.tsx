import { type QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactElement } from "react";
import type { DataRouter } from "react-router";
import { RouterProvider } from "react-router/dom";
import { StatusAnnouncements } from "../ui/Notice/StatusAnnouncements.tsx";
import { type ApiUseCases, ApiUseCasesContext } from "./apiUseCasesContext.ts";
import "../ui/tokens/tokens.gen.css";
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
      </StatusAnnouncements>
    </ApiUseCasesContext>
  </QueryClientProvider>
);
