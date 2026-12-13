import {
  type UseMutationResult,
  type UseQueryResult,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { unwrapApiResult } from "../../../api/apiErrors.ts";
import { identityKeys, sshKeys, sshKeysOptions } from "../../../api/identity.ts";

import type { RegisterSshKey, SshKey } from "../sshKeys.ts";

export const useSshKeys = (viewerId: string): UseQueryResult<readonly SshKey[]> =>
  useQuery(sshKeysOptions(viewerId));

export const useRegisterSshKey = (
  viewerId: string,
): UseMutationResult<SshKey, Error, RegisterSshKey> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: RegisterSshKey): Promise<SshKey> =>
      unwrapApiResult(await sshKeys.register(input)),
    onSuccess: async (): Promise<void> => {
      await client.invalidateQueries({ queryKey: identityKeys.sshKeys(viewerId) });
    },
  });
};

export const useDeleteSshKey = (viewerId: string): UseMutationResult<undefined, Error, string> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (id: string): Promise<undefined> => unwrapApiResult(await sshKeys.remove(id)),
    onSuccess: async (): Promise<void> => {
      await client.invalidateQueries({ queryKey: identityKeys.sshKeys(viewerId) });
    },
  });
};
