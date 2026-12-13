import {
  type QueryClient,
  type QueryFunctionContext,
  type UseQueryResult,
  useQuery,
} from "@tanstack/react-query";
import { sizeCatalogOptions } from "../../../api/compute.ts";
import {
  adminLendingInstancesOptions,
  type BorrowerInstance,
  borrowerInstancesKey,
} from "../../../api/lending.ts";

const loadBorrowerInstances = async (
  client: QueryClient,
  id: string,
): Promise<readonly BorrowerInstance[]> => {
  const instances = await client.fetchQuery({ ...adminLendingInstancesOptions(id), retry: false });
  if (instances.length === 0) {
    return [];
  }
  const sizes = await client.fetchQuery({ ...sizeCatalogOptions(), retry: false }).catch(() => []);
  const disks = new Map(sizes.map(({ id: sizeId, storageGiB }) => [sizeId, storageGiB]));
  return instances.map(({ id: instanceId, name, power, sizeId }) => ({
    configuredDiskGiB: disks.get(sizeId),
    id: instanceId,
    name,
    power,
  }));
};

const useBorrowerInstances = (id: string): UseQueryResult<readonly BorrowerInstance[]> =>
  useQuery({
    queryFn: ({
      client,
      queryKey: [, , , lendingId],
    }: QueryFunctionContext<ReturnType<typeof borrowerInstancesKey>>): Promise<
      readonly BorrowerInstance[]
    > => loadBorrowerInstances(client, lendingId),
    queryKey: borrowerInstancesKey(id),
  });

export { useBorrowerInstances };
