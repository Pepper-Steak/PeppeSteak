import { useQuery } from "@tanstack/react-query";
import { sizeCatalogOptions } from "../../../api/compute.ts";
import { adminLendingInstancesOptions, type BorrowerInstance } from "../../../api/lending.ts";
import type { LendingRead } from "../useNamedLendings.ts";

const useBorrowerInstances = (id: string): LendingRead<readonly BorrowerInstance[]> => {
  const instances = useQuery(adminLendingInstancesOptions(id));
  const hasInstances = (instances.data?.length ?? 0) > 0;
  const sizes = useQuery({ ...sizeCatalogOptions(), enabled: hasInstances });
  const refetch = (): void => {
    instances.refetch().catch(() => undefined);
    if (hasInstances) {
      sizes.refetch().catch(() => undefined);
    }
  };
  if (hasInstances && sizes.isPending) {
    return { data: undefined, error: instances.error ?? undefined, refetch };
  }
  const disks = new Map(sizes.data?.map(({ id: sizeId, storageGiB }) => [sizeId, storageGiB]));
  const data = instances.data?.map(({ id: instanceId, name, power, sizeId }) => ({
    configuredDiskGiB: disks.get(sizeId),
    id: instanceId,
    name,
    power,
  }));
  return { data, error: instances.error ?? undefined, refetch };
};

export { useBorrowerInstances };
