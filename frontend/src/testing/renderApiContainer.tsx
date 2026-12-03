import { type RenderResult, render } from "@testing-library/react";
import type { ReactElement } from "react";
import { createMemoryRouter, type RouteObject } from "react-router";
import { createPrepareInstanceStart } from "../application/compute/instancePower.ts";
import { createSshKeyUseCases } from "../application/identity/sshKeys.ts";
import {
  createOperationPoller,
  type PollingClock,
} from "../application/operation/pollOperation.ts";
import { createApiClient } from "../infrastructure/api/client.ts";
import { createInstancePowerApi } from "../infrastructure/compute/instancePowerApi.ts";
import { createSshKeyApi } from "../infrastructure/identity/sshKeyApi.ts";
import {
  browserPollingClock,
  generateIdempotencyKey,
} from "../infrastructure/operation/browserOperationPorts.ts";
import { createGetOperation } from "../infrastructure/operation/operationApi.ts";
import { App } from "../presentation/app/App.tsx";
import { createQueryClient } from "../presentation/query/queryClient.ts";
import { mockApiOrigin } from "./mockApi.ts";

export const renderApiContainer = (
  element: ReactElement,
  routes: RouteObject[] = [],
  path = "/example",
  clock: PollingClock = browserPollingClock,
): RenderResult => {
  const api = createApiClient(mockApiOrigin);
  const queryClient = createQueryClient();
  queryClient.setDefaultOptions({ queries: { gcTime: Number.POSITIVE_INFINITY, retry: false } });
  const router = createMemoryRouter([{ element, path: "/example" }, ...routes], {
    initialEntries: [path],
  });
  return render(
    <App
      apiUseCases={{
        pollOperation: createOperationPoller(createGetOperation(api), clock),
        prepareInstanceStart: createPrepareInstanceStart(
          createInstancePowerApi(api),
          generateIdempotencyKey,
        ),
        sshKeys: createSshKeyUseCases(createSshKeyApi(api)),
      }}
      queryClient={queryClient}
      router={router}
    />,
  );
};
