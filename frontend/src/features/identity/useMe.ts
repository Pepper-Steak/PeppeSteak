import { type Query, type UseQueryResult, useQuery, useQueryClient } from "@tanstack/react-query";
import { sessionKey, sessionOptions } from "../../api/identity.ts";
import { ownerChoices } from "./owner.ts";
import type { CurrentUser } from "./session.ts";

export const useMe = (): UseQueryResult<CurrentUser> => {
  const client = useQueryClient();
  const options = sessionOptions();
  const fetchMe = async (): Promise<CurrentUser> => {
    const me = await options.queryFn();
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
    return { ...me, borrowers: ownerChoices(me.id, me.borrowers) };
  };
  return useQuery({ ...options, queryFn: fetchMe, refetchOnWindowFocus: true });
};
