import { type QueryKey, type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ComputeInstance, InstanceConnection } from "../../../api/compute.ts";
import { connectionOptions, instanceOptions } from "../../../api/compute.ts";
import { lendingOptions } from "../../../api/lending.ts";
import { endpointsOptions } from "../../../api/publication.ts";
import type { BorrowerOwner } from "../../identity/public.ts";
import type { Lending } from "../../lending/public.ts";
import type { PublicationEndpoint } from "../../publication/public.ts";

const refreshIntervalMs = 3000;

type RefreshSchedule = typeof refreshIntervalMs | false;

interface QuerySnapshot<Data> {
  readonly state: { readonly data: Data | undefined };
}

interface InstanceDetailReads {
  readonly instance: UseQueryResult<ComputeInstance, Error>;
  readonly connection: UseQueryResult<InstanceConnection, Error>;
  readonly endpoints: UseQueryResult<readonly PublicationEndpoint[], Error>;
  readonly lending: UseQueryResult<Lending, Error>;
  readonly instanceKey: QueryKey;
}

interface InstanceDetailQueryDependencies {
  readonly owner: BorrowerOwner;
  readonly instanceId: string;
  readonly isDeleting: boolean;
}

const refreshInstance = ({ state }: QuerySnapshot<ComputeInstance>): RefreshSchedule => {
  if (state.data?.activeOperationId !== undefined) {
    return refreshIntervalMs;
  }
  return false;
};

const refreshConnection = ({ state }: QuerySnapshot<InstanceConnection>): RefreshSchedule => {
  if (state.data?.status === "preparing") {
    return refreshIntervalMs;
  }
  return false;
};

const endpointsRefreshFor =
  (
    instanceId: string,
  ): ((snapshot: QuerySnapshot<readonly PublicationEndpoint[]>) => RefreshSchedule) =>
  ({ state }: QuerySnapshot<readonly PublicationEndpoint[]>): RefreshSchedule => {
    const hasActiveEndpointOperation =
      state.data?.some(
        (endpoint: PublicationEndpoint) =>
          endpoint.instanceId === instanceId && endpoint.activeOperationId !== undefined,
      ) === true;
    if (hasActiveEndpointOperation) {
      return refreshIntervalMs;
    }
    return false;
  };

const useInstanceDetailQueries = ({
  owner,
  instanceId,
  isDeleting,
}: InstanceDetailQueryDependencies): InstanceDetailReads => {
  const key = instanceOptions(owner, instanceId).queryKey;
  const instance = useQuery<ComputeInstance>({
    ...instanceOptions(owner, instanceId),
    enabled: instanceId.length > 0 && !isDeleting,
    refetchInterval: refreshInstance,
  });
  const connection = useQuery<InstanceConnection>({
    ...connectionOptions(owner, instanceId),
    enabled: instance.data !== undefined,
    refetchInterval: refreshConnection,
  });
  const endpoints = useQuery<readonly PublicationEndpoint[]>({
    ...endpointsOptions(owner),
    refetchInterval: endpointsRefreshFor(instanceId),
  });
  const lending = useQuery<Lending>({
    ...lendingOptions(owner),
  });
  return { connection, endpoints, instance, instanceKey: key, lending };
};

const useInstanceDetailReads = (
  owner: BorrowerOwner,
  instanceId: string,
  isDeleting: boolean,
): InstanceDetailReads =>
  useInstanceDetailQueries({
    instanceId,
    isDeleting,
    owner,
  });

export type { InstanceDetailReads };
export { useInstanceDetailReads };
