import {
  type QueryClient,
  type QueryFunctionContext,
  type UseQueryResult,
  useQuery,
} from "@tanstack/react-query";
import { ApiQueryError } from "../../../api/apiErrors.ts";
import { adminOrganizationsOptions, adminUsersOptions } from "../../../api/identity.ts";
import {
  adminLendingEndpointsOptions,
  adminLendingInstancesOptions,
  adminLendingOptions,
  type BorrowerLending,
  lendingImpactKey,
} from "../../../api/lending.ts";
import type { LendingEndImpact } from "../lendingEnd.ts";

const borrowerName = async (
  client: QueryClient,
  lending: BorrowerLending,
): Promise<string | undefined> => {
  if (lending.borrowerKind === "user") {
    const users = await client.fetchQuery({ ...adminUsersOptions(), retry: false });
    return users.find(({ id }) => id === lending.borrowerId)?.displayName;
  }
  const organizations = await client.fetchQuery({ ...adminOrganizationsOptions(), retry: false });
  return organizations.find(({ id }) => id === lending.borrowerId)?.name;
};

const completed = <Data>(result: PromiseSettledResult<Data>): Data => {
  if (result.status === "rejected") {
    throw result.reason;
  }
  return result.value;
};

const loadImpact = async (client: QueryClient, id: string): Promise<LendingEndImpact> => {
  const lending = await client.fetchQuery({ ...adminLendingOptions(id), retry: false });
  const [nameResult, instanceResult, endpointResult] = await Promise.allSettled([
    borrowerName(client, lending),
    client.fetchQuery({ ...adminLendingInstancesOptions(id), retry: false }),
    client.fetchQuery({ ...adminLendingEndpointsOptions(id), retry: false }),
  ]);
  const name = completed(nameResult);
  const instances = completed(instanceResult);
  const publications = completed(endpointResult);
  if (name === undefined || name.trim().length === 0) {
    throw new ApiQueryError({ kind: "unexpected", status: undefined });
  }
  return {
    id,
    instances: instances.map((instance) => instance.name),
    name,
    publications: publications.map((endpoint) => endpoint.publicName),
    status: lending.status,
  };
};

const useLendingImpact = (id: string): UseQueryResult<LendingEndImpact> =>
  useQuery({
    queryFn: ({
      client,
      queryKey: [, , lendingId],
    }: QueryFunctionContext<ReturnType<typeof lendingImpactKey>>): Promise<LendingEndImpact> =>
      loadImpact(client, lendingId),
    queryKey: lendingImpactKey(id),
  });

export { useLendingImpact };
