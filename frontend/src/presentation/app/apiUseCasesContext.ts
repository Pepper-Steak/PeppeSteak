import { createContext, useContext } from "react";
import type {
  LoginReturn,
  OwnerPreference,
  SessionApi,
} from "../../application/identity/session.ts";
import type { SshKeyFileReaderPort, SshKeyPort } from "../../application/identity/sshKeys.ts";
import type { ConsoleReads } from "../../application/lending/consoleReads.ts";
import type { LenderBorrowers } from "../../application/lending/lenderBorrowers.ts";
import type { SubmitOperation } from "../../application/operation/operation.ts";
import type { PollOperation } from "../../application/operation/pollOperation.ts";

export interface ApiUseCases {
  readonly consoleReads: ConsoleReads;
  readonly lenderBorrowers: LenderBorrowers;
  readonly loginReturn: LoginReturn;
  readonly ownerPreference: OwnerPreference;
  readonly session: SessionApi;
  readonly sshKeyFileReader: SshKeyFileReaderPort;
  readonly sshKeys: SshKeyPort;
  readonly prepareInstanceStart: (instanceId: string) => SubmitOperation;
  readonly pollOperation: PollOperation;
}

export const ApiUseCasesContext = createContext<ApiUseCases | undefined>(undefined);

export const useApiUseCases = (): ApiUseCases => {
  const useCases = useContext(ApiUseCasesContext);
  if (useCases === undefined) {
    throw new Error("API のユースケースが注入されていません。");
  }
  return useCases;
};
