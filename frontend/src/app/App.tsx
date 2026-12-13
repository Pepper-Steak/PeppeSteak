import { type QueryClient, QueryClientProvider } from "@tanstack/react-query";
// biome-ignore lint/correctness/noUnresolvedImports: React 19 exports Suspense at runtime; its CommonJS entrypoint is opaque to static resolution.
import { lazy, type ReactElement, Suspense } from "react";
import type { DataRouter } from "react-router";
import { RouterProvider } from "react-router/dom";
import { StatusAnnouncements } from "../components/ui/Notice/StatusAnnouncements.tsx";
// トークンの font-sans・font-mono が指す書体。CSP が font-src 'self' のため、外部 CDN ではなく自前で配る。
// 太さはトークンの文字の役割で使うもの（本文 400、強調 500、見出し 700、コード 400）だけを読み込む。
import "@fontsource/ibm-plex-sans-jp/400.css";
import "@fontsource/ibm-plex-sans-jp/500.css";
import "@fontsource/ibm-plex-sans-jp/700.css";
import "@fontsource/ibm-plex-mono/400.css";
import "../components/ui/base/base.css";

const devMockControls = (): ReturnType<typeof lazy> | undefined => {
  if (import.meta.env.MODE === "mock") {
    return lazy(() =>
      import("./ManualMockControls.tsx").then(({ ManualMockControls: component }) => ({
        default: component,
      })),
    );
  }
  return undefined;
};

const ManualMockControls = devMockControls();

export interface AppProps {
  readonly queryClient: QueryClient;
  /** main.tsx で createAppRouter から作る。テストでは createMemoryRouter で差し替える。 */
  readonly router: DataRouter;
}

/** 画面全体の入口。トークンと基本の CSS をここで1回だけ読み込む。 */
export const App = ({ queryClient, router }: AppProps): ReactElement => (
  <QueryClientProvider client={queryClient}>
    <StatusAnnouncements>
      <RouterProvider router={router} />
      {ManualMockControls !== undefined && (
        <Suspense fallback={undefined}>
          <ManualMockControls />
        </Suspense>
      )}
    </StatusAnnouncements>
  </QueryClientProvider>
);
