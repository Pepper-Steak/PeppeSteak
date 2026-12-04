import {
  type UseMutationResult,
  type UseQueryResult,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import type { RegisterSshKey, SshKey } from "../../../application/identity/sshKeys.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { ownerQueryKey } from "../../query/queryKeys.ts";

const sshKeysQueryKey = (viewerId: string): ReturnType<typeof ownerQueryKey> =>
  ownerQueryKey("identity", { id: viewerId, kind: "user" }, "ssh-keys");

export const useSshKeys = (viewerId: string): UseQueryResult<readonly SshKey[]> => {
  const { sshKeys } = useApiUseCases();
  return useQuery({
    queryFn: async () => unwrapApiResult(await sshKeys.list()),
    queryKey: sshKeysQueryKey(viewerId),
  });
};

export const useRegisterSshKey = (
  viewerId: string,
): UseMutationResult<SshKey, Error, RegisterSshKey> => {
  const { sshKeys } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: RegisterSshKey): Promise<SshKey> =>
      unwrapApiResult(await sshKeys.register(input)),
    onSuccess: async (): Promise<void> => {
      await client.invalidateQueries({ queryKey: sshKeysQueryKey(viewerId) });
    },
  });
};

export const useDeleteSshKey = (viewerId: string): UseMutationResult<undefined, Error, string> => {
  const { sshKeys } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (id: string): Promise<undefined> => unwrapApiResult(await sshKeys.remove(id)),
    onSuccess: async (): Promise<void> => {
      await client.invalidateQueries({ queryKey: sshKeysQueryKey(viewerId) });
    },
  });
};
