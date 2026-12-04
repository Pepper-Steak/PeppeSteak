import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { SshKey } from "../../../application/identity/sshKeys.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { ownerQueryKey } from "../../query/queryKeys.ts";

export const useSshKeys = (viewerId: string): UseQueryResult<readonly SshKey[]> => {
  const { sshKeys } = useApiUseCases();
  return useQuery({
    queryFn: async () => unwrapApiResult(await sshKeys.list()),
    queryKey: ownerQueryKey("identity", { id: viewerId, kind: "user" }, "ssh-keys"),
  });
};
