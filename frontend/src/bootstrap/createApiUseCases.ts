import { createPrepareInstanceStart } from "../application/compute/instancePower.ts";
import { createComputeUseCases } from "../application/compute/instances.ts";
import { createLenderOrganizationUseCases } from "../application/identity/lenderOrganizations.ts";
import { createOrganizationUseCases } from "../application/identity/organizations.ts";
import { createSessionUseCases } from "../application/identity/session.ts";
import { createSshKeyUseCases } from "../application/identity/sshKeys.ts";
import { createOperationReads } from "../application/operation/operationReads.ts";
import {
  createOperationPoller,
  type PollingClock,
} from "../application/operation/pollOperation.ts";
import { createPublicationUseCases } from "../application/publication/endpoints.ts";
import { createApiClient } from "../infrastructure/api/client.ts";
import { browserCopyText } from "../infrastructure/clipboard/browserCopyText.ts";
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
import { createLendingAdminApi } from "../infrastructure/lending/lendingAdminApi.ts";
import {
  browserPollingClock,
  generateIdempotencyKey,
} from "../infrastructure/operation/browserOperationPorts.ts";
import { createGetOperation } from "../infrastructure/operation/operationApi.ts";
import { createOperationReadsApi } from "../infrastructure/operation/operationReadsApi.ts";
import { createPublicationApi } from "../infrastructure/publication/endpointsApi.ts";
import type { ApiUseCases } from "../presentation/app/apiUseCasesContext.ts";

export const createApiUseCases = (
  origin: string,
  clock: PollingClock = browserPollingClock,
): ApiUseCases => {
  const api = createApiClient(origin);
  const generateKey = generateIdempotencyKey;
  const lendingAdmin = createLendingAdminApi(api);
  return {
    clipboard: browserCopyText,
    compute: createComputeUseCases(createInstancesApi(api), generateKey),
    consoleReads: createConsoleReads(api),
    lenderOrganizations: createLenderOrganizationUseCases(
      createLenderOrganizationApi(api),
      lendingAdmin,
    ),
    lendingAdmin,
    loginReturn: browserLoginReturn,
    organizationDraft: browserOrganizationDraftStore,
    organizations: createOrganizationUseCases(createOrganizationApi(api)),
    ownerPreference: browserOwnerPreference,
    pollOperation: createOperationPoller(createGetOperation(api), clock),
    operations: createOperationReads(createOperationReadsApi(api), generateKey),
    publication: createPublicationUseCases(createPublicationApi(api)),
    prepareInstanceStart: createPrepareInstanceStart(createInstancePowerApi(api), generateKey),
    session: createSessionUseCases(createSessionApi(api)),
    sshKeyFileReader: browserSshKeyFileReader,
    sshKeys: createSshKeyUseCases(createSshKeyApi(api)),
  };
};
