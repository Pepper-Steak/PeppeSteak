import { createContext, useContext } from "react";
import type { CopyTextPort } from "../../application/clipboard/copyText.ts";
import type { HostAdmin } from "../../application/compute/hostAdmin.ts";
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
import type { LenderBorrowers } from "../../application/lending/lenderBorrowers.ts";
import type { LenderOverview } from "../../application/lending/lenderOverview.ts";
import type { LendingAdminPort } from "../../application/lending/lendingAdmin.ts";
import type { LendingEndUseCases } from "../../application/lending/lendingEnd.ts";
import type { OperationHistory } from "../../application/operation/history.ts";
import type { SubmitOperation } from "../../application/operation/operation.ts";
import type { OperationReads } from "../../application/operation/operationReads.ts";
import type { PollOperation } from "../../application/operation/pollOperation.ts";
import type { PublicationUseCases } from "../../application/publication/endpoints.ts";
import type { PublicationActionUseCases } from "../../application/publication/publications.ts";

export interface ApiUseCases {
  readonly clipboard: CopyTextPort;
  readonly publicationHost: string | undefined;
  readonly compute: ComputeUseCases;
  readonly hostAdmin: HostAdmin;
  readonly consoleReads: ConsoleReads;
  readonly lenderOrganizations: LenderOrganizationUseCases;
  readonly lendingAdmin: LendingAdminPort;
  readonly organizationDraft: OrganizationDraftStore;
  readonly organizations: OrganizationPort;
  readonly lenderOverview: LenderOverview;
  readonly lendingEnd: LendingEndUseCases;
  readonly lenderBorrowers: LenderBorrowers;
  readonly loginReturn: LoginReturn;
  readonly operationHistory: OperationHistory;
  readonly ownerPreference: OwnerPreference;
  readonly session: SessionApi;
  readonly sshKeyFileReader: SshKeyFileReaderPort;
  readonly sshKeys: SshKeyPort;
  readonly prepareInstanceStart: (instanceId: string) => SubmitOperation;
  readonly pollOperation: PollOperation;
  readonly operations: OperationReads;
  readonly publication: PublicationUseCases;
  readonly publicationActions: PublicationActionUseCases;
}

export const ApiUseCasesContext = createContext<ApiUseCases | undefined>(undefined);

export const useApiUseCases = (): ApiUseCases => {
  const useCases = useContext(ApiUseCasesContext);
  if (useCases === undefined) {
    throw new Error("API のユースケースが注入されていません。");
  }
  return useCases;
};
