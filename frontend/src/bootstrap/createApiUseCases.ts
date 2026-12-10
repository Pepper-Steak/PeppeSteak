import { createPrepareInstanceStart } from "../application/compute/instancePower.ts";
import { createComputeUseCases } from "../application/compute/instances.ts";
import { createLenderOrganizationUseCases } from "../application/identity/lenderOrganizations.ts";
import { createOrganizationUseCases } from "../application/identity/organizations.ts";
import { createSessionUseCases } from "../application/identity/session.ts";
import { createSshKeyUseCases } from "../application/identity/sshKeys.ts";
import { createLenderBorrowers } from "../application/lending/lenderBorrowers.ts";
import { createLendingEndUseCases } from "../application/lending/lendingEnd.ts";
import { createOperationHistory } from "../application/operation/history.ts";
import { createOperationReads } from "../application/operation/operationReads.ts";
import {
  createOperationPoller,
  type PollingClock,
} from "../application/operation/pollOperation.ts";
import { createPublicationUseCases } from "../application/publication/endpoints.ts";
import { createPublicationActionUseCases } from "../application/publication/publications.ts";
import { createApiClient } from "../infrastructure/api/client.ts";
import { browserCopyText } from "../infrastructure/clipboard/browserCopyText.ts";
import { createHostAdmin } from "../infrastructure/compute/hostAdminApi.ts";
import { createInstancePowerApi } from "../infrastructure/compute/instancePowerApi.ts";
import { createInstancesApi } from "../infrastructure/compute/instancesApi.ts";
import {
  browserLoginReturn,
  browserOwnerPreference,
} from "../infrastructure/identity/consolePreferences.ts";
import {
  createLenderOrganizationApi,
  createOrganizationApi,
} from "../infrastructure/identity/organizationApi.ts";
import { browserOrganizationDraftStore } from "../infrastructure/identity/organizationDraftStorage.ts";
import { createSessionApi } from "../infrastructure/identity/sessionApi.ts";
import { createSshKeyApi } from "../infrastructure/identity/sshKeyApi.ts";
import { browserSshKeyFileReader } from "../infrastructure/identity/sshKeyFileReader.ts";
import { createConsoleReads } from "../infrastructure/lending/consoleReadsApi.ts";
import { createLenderBorrowersApi } from "../infrastructure/lending/lenderBorrowersApi.ts";
import { createLenderOverview } from "../infrastructure/lending/lenderOverviewApi.ts";
import { createLendingAdminApi } from "../infrastructure/lending/lendingAdminApi.ts";
import { createLendingEndApi } from "../infrastructure/lending/lendingEndApi.ts";
import {
  browserPollingClock,
  generateIdempotencyKey,
} from "../infrastructure/operation/browserOperationPorts.ts";
import { createGetOperation } from "../infrastructure/operation/operationApi.ts";
import { createOperationHistoryApi } from "../infrastructure/operation/operationHistoryApi.ts";
import { createOperationReadsApi } from "../infrastructure/operation/operationReadsApi.ts";
import { createPublicationApi } from "../infrastructure/publication/endpointsApi.ts";
import { createPublicationActionApi } from "../infrastructure/publication/publicationApi.ts";
import type { ApiUseCases } from "../presentation/app/apiUseCasesContext.ts";

export const createApiUseCases = (
  origin: string,
  clock: PollingClock = browserPollingClock,
  publicationHost?: string,
): ApiUseCases => {
  const api = createApiClient(origin);
  const generateKey = generateIdempotencyKey;
  const lendingAdmin = createLendingAdminApi(api);
  return {
    clipboard: browserCopyText,
    publicationHost,
    compute: createComputeUseCases(createInstancesApi(api), generateKey),
    hostAdmin: createHostAdmin(api),
    consoleReads: createConsoleReads(api),
    lenderOrganizations: createLenderOrganizationUseCases(
      createLenderOrganizationApi(api),
      lendingAdmin,
    ),
    lendingAdmin,
    lenderOverview: createLenderOverview(api),
    lendingEnd: createLendingEndUseCases(createLendingEndApi(api), generateIdempotencyKey),
    lenderBorrowers: createLenderBorrowers(createLenderBorrowersApi(api), generateIdempotencyKey),
    loginReturn: browserLoginReturn,
    organizationDraft: browserOrganizationDraftStore,
    organizations: createOrganizationUseCases(createOrganizationApi(api)),
    operationHistory: createOperationHistory(
      createOperationHistoryApi(api),
      generateIdempotencyKey,
    ),
    ownerPreference: browserOwnerPreference,
    pollOperation: createOperationPoller(createGetOperation(api), clock),
    operations: createOperationReads(createOperationReadsApi(api), generateKey),
    publication: createPublicationUseCases(createPublicationApi(api)),
    publicationActions: createPublicationActionUseCases(
      createPublicationActionApi(api),
      generateKey,
    ),
    prepareInstanceStart: createPrepareInstanceStart(createInstancePowerApi(api), generateKey),
    session: createSessionUseCases(createSessionApi(api)),
    sshKeyFileReader: browserSshKeyFileReader,
    sshKeys: createSshKeyUseCases(createSshKeyApi(api)),
  };
};
