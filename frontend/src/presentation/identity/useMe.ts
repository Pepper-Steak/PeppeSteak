import { type Query, type UseQueryResult, useQuery, useQueryClient } from "@tanstack/react-query";
import type { CurrentUser } from "../../application/identity/session.ts";
import { unwrapApiResult } from "../api/apiErrors.ts";
import { useApiUseCases } from "../app/apiUseCasesContext.ts";

const sessionKey = ["identity", "me"] as const;

export const useMe = (): UseQueryResult<CurrentUser> => {
  const { session } = useApiUseCases();
  const client = useQueryClient();
  const fetchMe = async (): Promise<CurrentUser> => {
    const me = unwrapApiResult(await session.getMe());
    const previous = client.getQueryData<CurrentUser>(sessionKey);
    if (previous !== undefined && (previous.id !== me.id || previous.role !== me.role)) {
      client.getMutationCache().clear();
      client.removeQueries({
        predicate: ({ queryKey }: Query) =>
          queryKey.length !== sessionKey.length ||
          queryKey[0] !== sessionKey[0] ||
          queryKey[1] !== sessionKey[1],
      });
    }
    return me;
  };
  return useQuery({ queryFn: fetchMe, queryKey: sessionKey, refetchOnWindowFocus: true });
};
