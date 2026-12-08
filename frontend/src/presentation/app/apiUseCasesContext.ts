import { createContext, useContext } from "react";
import type { CopyTextPort } from "../../application/clipboard/copyText.ts";
import type { ComputeUseCases } from "../../application/compute/instances.ts";
import type { LenderOrganizationUseCases } from "../../application/identity/lenderOrganizations.ts";
import type { OrganizationDraftStore } from "../../application/identity/organizationDraft.ts";
import type { OrganizationPort } from "../../application/identity/organizations.ts";
import type {
  LoginReturn,
  OwnerPreference,
  SessionApi,
} from "../../application/identity/session.ts";
import type { SshKeyFileReaderPort, SshKeyPort } from "../../application/identity/sshKeys.ts";
import type { ConsoleReads } from "../../application/lending/consoleReads.ts";
import type { LendingAdminPort } from "../../application/lending/lendingAdmin.ts";
import type { SubmitOperation } from "../../application/operation/operation.ts";
import type { OperationReads } from "../../application/operation/operationReads.ts";
import type { PollOperation } from "../../application/operation/pollOperation.ts";
import type { PublicationUseCases } from "../../application/publication/endpoints.ts";

export interface ApiUseCases {
  readonly clipboard: CopyTextPort;
  readonly compute: ComputeUseCases;
  readonly consoleReads: ConsoleReads;
  readonly lenderOrganizations: LenderOrganizationUseCases;
  readonly lendingAdmin: LendingAdminPort;
  readonly organizationDraft: OrganizationDraftStore;
  readonly organizations: OrganizationPort;
  readonly loginReturn: LoginReturn;
  readonly ownerPreference: OwnerPreference;
  readonly session: SessionApi;
  readonly sshKeyFileReader: SshKeyFileReaderPort;
  readonly sshKeys: SshKeyPort;
  readonly prepareInstanceStart: (instanceId: string) => SubmitOperation;
  readonly pollOperation: PollOperation;
  readonly operations: OperationReads;
  readonly publication: PublicationUseCases;
}

export const ApiUseCasesContext = createContext<ApiUseCases | undefined>(undefined);

export const useApiUseCases = (): ApiUseCases => {
  const useCases = useContext(ApiUseCasesContext);
  if (useCases === undefined) {
    throw new Error("API のユースケースが注入されていません。");
  }
  return useCases;
};
