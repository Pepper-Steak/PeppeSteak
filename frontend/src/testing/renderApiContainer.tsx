import type { QueryClient } from "@tanstack/react-query";
import { type RenderResult, render } from "@testing-library/react";
import type { ReactElement } from "react";
import { createMemoryRouter, type DataRouter, type RouteObject } from "react-router";
import { App } from "../app/App.tsx";
import { createQueryClient } from "../app/queryClient.ts";
import { appRoutes } from "../app/routes.tsx";

type AppRenderResult = RenderResult & { readonly queryClient: QueryClient };

const renderApp = (router: DataRouter): AppRenderResult => {
  const queryClient = createQueryClient();
  queryClient.setDefaultOptions({ queries: { gcTime: Number.POSITIVE_INFINITY, retry: false } });
  const view = render(<App queryClient={queryClient} router={router} />);
  return { ...view, queryClient };
};

export const renderApiContainer = (
  element: ReactElement,
  routes: RouteObject[] = [],
  path = "/example",
): RenderResult =>
  renderApp(
    createMemoryRouter([{ element, path: "/example" }, ...routes], { initialEntries: [path] }),
  );

export const renderConsole = (path = "/console/"): AppRenderResult =>
  renderApp(createMemoryRouter(appRoutes(), { basename: "/console", initialEntries: [path] }));
