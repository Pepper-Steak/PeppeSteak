import type { QueryClient } from "@tanstack/react-query";
import { type RenderResult, render } from "@testing-library/react";
import type { ReactElement } from "react";
import { createMemoryRouter, type DataRouter, type Location, type RouteObject } from "react-router";
import { App } from "../app/App.tsx";
import { createQueryClient } from "../app/queryClient.ts";
import { appRoutes } from "../app/routes.tsx";

type AppRenderResult = RenderResult & { readonly queryClient: QueryClient };

const renderedClients = new Set<QueryClient>();

const renderApp = (router: DataRouter): AppRenderResult => {
  const queryClient = createQueryClient();
  queryClient.setDefaultOptions({ queries: { gcTime: Number.POSITIVE_INFINITY, retry: false } });
  renderedClients.add(queryClient);
  const view = render(<App queryClient={queryClient} router={router} />);
  return { ...view, queryClient };
};

/**
 * 描いた画面のキャッシュを捨てる。モック API を閉じた後に取り直しが走り、
 * 実際のネットワークや次のテストのモックへ要求が漏れないようにする。
 */
export const releaseRenderedApps = (): void => {
  for (const client of renderedClients) {
    client.clear();
  }
  renderedClients.clear();
};

export const renderApiContainer = (
  element: ReactElement,
  routes: RouteObject[] = [],
  path = "/example",
): RenderResult =>
  renderApp(
    createMemoryRouter([{ element, path: "/example" }, ...routes], { initialEntries: [path] }),
  );

export const renderConsole = (path: string | Partial<Location> = "/console/"): AppRenderResult =>
  renderApp(createMemoryRouter(appRoutes(), { basename: "/console", initialEntries: [path] }));
