import { createBrowserRouter, type DataRouter, type RouteObject } from "react-router";
import { NotBuiltPage } from "./NotBuiltPage.tsx";
import { RouteErrorContainer } from "./RouteErrorContainer.tsx";

const trailingSlash = /\/$/u;

const productRoutes: RouteObject[] = [{ element: <NotBuiltPage />, path: "*" }];

/**
 * 画面の一覧（docs/architecture/screens.md）。画面を作ったら productRoutes に足す。
 * 部品の一覧（/console/_ui）は開発サーバーでだけ出す。import.meta.env.DEV を直接書くと、本番のビルドから消える。
 */
const pageRoutes = (): RouteObject[] => {
  if (import.meta.env.DEV) {
    const catalogRoute: RouteObject = {
      // 読み込みの間は何も出さない。
      hydrateFallbackElement: null,
      lazy: async (): Promise<Pick<RouteObject, "Component">> => {
        const catalog = await import("../catalog/UiCatalog.tsx");
        // biome-ignore lint/style/useNamingConvention: react-router の lazy が返す決まった名前。
        return { Component: catalog.UiCatalog };
      },
      path: "_ui",
    };
    return [catalogRoute, ...productRoutes];
  }
  return productRoutes;
};

/** すべての画面を、予期しない例外の受け皿（RouteErrorContainer）の下に置く。 */
export const appRoutes = (): RouteObject[] => [
  { children: pageRoutes(), errorElement: <RouteErrorContainer />, path: "/" },
];

/** basePath は Vite の base（import.meta.env.BASE_URL、例: /console/）。main.ts から渡す。 */
export const createAppRouter = (basePath: string): DataRouter =>
  createBrowserRouter(appRoutes(), { basename: basePath.replace(trailingSlash, "") });
