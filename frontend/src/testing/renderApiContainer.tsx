import type { QueryClient } from "@tanstack/react-query";
import { type RenderResult, render } from "@testing-library/react";
import type { ReactElement } from "react";
import { createMemoryRouter, type DataRouter, type RouteObject } from "react-router";
import type { PollingClock } from "../application/operation/pollOperation.ts";
import { createApiUseCases } from "../bootstrap/createApiUseCases.ts";
import { App } from "../presentation/app/App.tsx";
import { appRoutes } from "../presentation/app/routes.tsx";
import { createQueryClient } from "../presentation/query/queryClient.ts";
import { mockApiOrigin } from "./mockApi.ts";

type AppRenderResult = RenderResult & { readonly queryClient: QueryClient };

const renderApp = (router: DataRouter, clock?: PollingClock): AppRenderResult => {
  const queryClient = createQueryClient();
  queryClient.setDefaultOptions({ queries: { gcTime: Number.POSITIVE_INFINITY, retry: false } });
  const view = render(
    <App
      apiUseCases={createApiUseCases(mockApiOrigin, clock)}
      queryClient={queryClient}
      router={router}
    />,
  );
  return { ...view, queryClient };
};

export const renderApiContainer = (
  element: ReactElement,
  routes: RouteObject[] = [],
  path = "/example",
  clock?: PollingClock,
): RenderResult =>
  renderApp(
    createMemoryRouter([{ element, path: "/example" }, ...routes], { initialEntries: [path] }),
    clock,
  );

export const renderConsole = (path = "/console/"): AppRenderResult =>
  renderApp(createMemoryRouter(appRoutes(), { basename: "/console", initialEntries: [path] }));
