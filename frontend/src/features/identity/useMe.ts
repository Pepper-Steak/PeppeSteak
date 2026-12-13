import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import { type CurrentUser, sessionOptions } from "../../api/identity.ts";
import { ownerChoices } from "./owner.ts";

const withOwnerChoices = (me: CurrentUser): CurrentUser => ({
  ...me,
  borrowers: ownerChoices(me.id, me.borrowers),
});

export const useMe = (): UseQueryResult<CurrentUser> =>
  useQuery({ ...sessionOptions(), refetchOnWindowFocus: true, select: withOwnerChoices });
