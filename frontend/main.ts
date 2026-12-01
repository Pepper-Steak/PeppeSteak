/**
 * ブラウザ側の composition root。
 * src/application のユースケースに src/infrastructure の adapter を注入し、
 * src/presentation の UI を起動する入口。業務ルールはここに置かない。
 */
import React from "react";
import { createRoot } from "react-dom/client";
import { createPrepareInstanceStart } from "./src/application/compute/instancePower.ts";
import { createSshKeyUseCases } from "./src/application/identity/sshKeys.ts";
import { createOperationPoller } from "./src/application/operation/pollOperation.ts";
import { createApiClient } from "./src/infrastructure/api/client.ts";
import { createInstancePowerApi } from "./src/infrastructure/compute/instancePowerApi.ts";
import { createSshKeyApi } from "./src/infrastructure/identity/sshKeyApi.ts";
import {
  browserPollingClock,
  generateIdempotencyKey,
} from "./src/infrastructure/operation/browserOperationPorts.ts";
import { createGetOperation } from "./src/infrastructure/operation/operationApi.ts";
import { App } from "./src/presentation/app/App.tsx";
import type { ApiUseCases } from "./src/presentation/app/apiUseCasesContext.ts";
import { createAppRouter } from "./src/presentation/app/routes.tsx";
import { createQueryClient } from "./src/presentation/query/queryClient.ts";

const bootstrap = (): void => {
  const container = document.querySelector("#root");
  if (container === null) {
    throw new Error("index.html に #root がありません。");
  }
  const api = createApiClient(globalThis.location.origin);
  const apiUseCases: ApiUseCases = {
    pollOperation: createOperationPoller(createGetOperation(api), browserPollingClock),
    prepareInstanceStart: createPrepareInstanceStart(
      createInstancePowerApi(api),
      generateIdempotencyKey,
    ),
    sshKeys: createSshKeyUseCases(createSshKeyApi(api)),
  };
  const queryClient = createQueryClient();
  const router = createAppRouter(import.meta.env.BASE_URL);
  createRoot(container).render(
    React.createElement(
      React.StrictMode,
      undefined,
      React.createElement(App, { apiUseCases, queryClient, router }),
    ),
  );
};

bootstrap();
