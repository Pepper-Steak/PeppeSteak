import { createContext, useContext } from "react";
import type { SshKeyPort } from "../../application/identity/sshKeys.ts";
import type { SubmitOperation } from "../../application/operation/operation.ts";
import type { PollOperation } from "../../application/operation/pollOperation.ts";

export interface ApiUseCases {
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
