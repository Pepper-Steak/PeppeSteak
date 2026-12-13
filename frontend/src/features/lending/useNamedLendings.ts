import {
  type QueryClient,
  type QueryFunctionContext,
  type UseQueryResult,
  useQuery,
} from "@tanstack/react-query";
import { adminOrganizationsOptions, adminUsersOptions } from "../../api/identity.ts";
import { adminLendingsOptions, type BorrowerLending, namedLendingsKey } from "../../api/lending.ts";

const loadNamedLendings = async (client: QueryClient): Promise<readonly BorrowerLending[]> => {
  const lendings = await client.fetchQuery({ ...adminLendingsOptions(), retry: false });
  if (lendings.length === 0) {
    return lendings;
  }
  const [users, organizations] = await Promise.all([
    client.fetchQuery({ ...adminUsersOptions(), retry: false }).catch(() => []),
    client.fetchQuery({ ...adminOrganizationsOptions(), retry: false }).catch(() => []),
  ]);
  const names = new Map<string, string>();
  for (const user of users) {
    names.set(`user:${user.id}`, user.displayName);
  }
  for (const organization of organizations) {
    names.set(`organization:${organization.id}`, organization.name);
  }
  return lendings.map(({ id, borrowerId, borrowerKind, expiresAt, limits, status, usage }) => ({
    borrowerId,
    borrowerKind,
    expiresAt,
    id,
    limits,
    status,
    usage,
    name: names.get(`${borrowerKind}:${borrowerId}`),
  }));
};

const useNamedLendings = <Data = readonly BorrowerLending[]>(
  select?: (data: readonly BorrowerLending[]) => Data,
): UseQueryResult<Data> =>
  useQuery({
    queryFn: ({ client }: QueryFunctionContext): Promise<readonly BorrowerLending[]> =>
      loadNamedLendings(client),
    queryKey: namedLendingsKey,
    ...(select && { select }),
  });

export { useNamedLendings };
