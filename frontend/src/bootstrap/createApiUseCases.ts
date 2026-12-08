import { createPrepareInstanceStart } from "../application/compute/instancePower.ts";
import { createSessionUseCases } from "../application/identity/session.ts";
import { createSshKeyUseCases } from "../application/identity/sshKeys.ts";
import { createOperationHistory } from "../application/operation/history.ts";
import {
  createOperationPoller,
  type PollingClock,
} from "../application/operation/pollOperation.ts";
import { createApiClient } from "../infrastructure/api/client.ts";
import { createInstancePowerApi } from "../infrastructure/compute/instancePowerApi.ts";
import {
  browserLoginReturn,
  browserOwnerPreference,
} from "../infrastructure/identity/consolePreferences.ts";
import { createSessionApi } from "../infrastructure/identity/sessionApi.ts";
import { createSshKeyApi } from "../infrastructure/identity/sshKeyApi.ts";
import { browserSshKeyFileReader } from "../infrastructure/identity/sshKeyFileReader.ts";
import { createConsoleReads } from "../infrastructure/lending/consoleReadsApi.ts";
import {
  browserPollingClock,
  generateIdempotencyKey,
} from "../infrastructure/operation/browserOperationPorts.ts";
import { createGetOperation } from "../infrastructure/operation/operationApi.ts";
import { createOperationHistoryApi } from "../infrastructure/operation/operationHistoryApi.ts";
import type { ApiUseCases } from "../presentation/app/apiUseCasesContext.ts";

export const createApiUseCases = (
  origin: string,
  clock: PollingClock = browserPollingClock,
): ApiUseCases => {
  const api = createApiClient(origin);
  return {
    consoleReads: createConsoleReads(api),
    loginReturn: browserLoginReturn,
    operationHistory: createOperationHistory(
      createOperationHistoryApi(api),
      generateIdempotencyKey,
    ),
    ownerPreference: browserOwnerPreference,
    pollOperation: createOperationPoller(createGetOperation(api), clock),
    prepareInstanceStart: createPrepareInstanceStart(
      createInstancePowerApi(api),
      generateIdempotencyKey,
    ),
    session: createSessionUseCases(createSessionApi(api)),
    sshKeyFileReader: browserSshKeyFileReader,
    sshKeys: createSshKeyUseCases(createSshKeyApi(api)),
  };
};
