import { type QueryKey, type UseQueryResult, useQuery } from "@tanstack/react-query";
import type {
  ComputeInstance,
  ComputeUseCases,
  InstanceConnection,
} from "../../../application/compute/instances.ts";
import {
  type BorrowerOwner,
  requireOwnerId,
} from "../../../application/identity/ownerSelection.ts";
import type { ConsoleReads, Lending } from "../../../application/lending/consoleReads.ts";
import type {
  PublicationEndpoint,
  PublicationUseCases,
} from "../../../application/publication/endpoints.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { itemQueryKey, ownerQueryKey } from "../../query/queryKeys.ts";

const refreshIntervalMs = 3000;
const noOwnerInstanceKey: QueryKey = ["compute", "no-owner", "instance"];
const noOwnerEndpointsKey: QueryKey = ["publication", "no-owner", "endpoints"];
const noOwnerLendingKey: QueryKey = ["lending", "no-owner"];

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
  readonly owner: BorrowerOwner | undefined;
  readonly instanceId: string;
  readonly isDeleting: boolean;
  readonly compute: ComputeUseCases;
  readonly publication: PublicationUseCases;
  readonly getLending: ConsoleReads["getLending"];
}

const instanceKey = (owner: BorrowerOwner | undefined, instanceId: string): QueryKey => {
  if (owner === undefined) {
    return [...noOwnerInstanceKey, instanceId];
  }
  return itemQueryKey("compute", owner, "instances", instanceId);
};

const endpointsKey = (owner: BorrowerOwner | undefined): QueryKey => {
  if (owner === undefined) {
    return noOwnerEndpointsKey;
  }
  return ownerQueryKey("publication", owner, "endpoints");
};

const lendingKey = (owner: BorrowerOwner | undefined): QueryKey => {
  if (owner === undefined) {
    return noOwnerLendingKey;
  }
  return ownerQueryKey("lending", owner, "home");
};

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

const connectionKey = (owner: BorrowerOwner | undefined, instanceId: string): QueryKey => {
  if (owner === undefined) {
    return ["compute", "none", "", "connection", instanceId];
  }
  return itemQueryKey("compute", owner, "connection", instanceId);
};

const useInstanceDetailQueries = ({
  owner,
  instanceId,
  isDeleting,
  compute,
  publication,
  getLending,
}: InstanceDetailQueryDependencies): InstanceDetailReads => {
  const key = instanceKey(owner, instanceId);
  const instance = useQuery<ComputeInstance>({
    enabled: owner !== undefined && instanceId.length > 0 && !isDeleting,
    queryFn: async (): Promise<ComputeInstance> =>
      unwrapApiResult(await compute.getInstance(instanceId)),
    queryKey: key,
    refetchInterval: refreshInstance,
  });
  const connection = useQuery<InstanceConnection>({
    enabled: instance.data !== undefined,
    queryFn: async (): Promise<InstanceConnection> =>
      unwrapApiResult(await compute.getConnection(instanceId)),
    queryKey: connectionKey(owner, instanceId),
    refetchInterval: refreshConnection,
  });
  const endpoints = useQuery<readonly PublicationEndpoint[]>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<readonly PublicationEndpoint[]> =>
      unwrapApiResult(await publication.listEndpoints(requireOwnerId(owner))),
    queryKey: endpointsKey(owner),
    refetchInterval: endpointsRefreshFor(instanceId),
  });
  const lending = useQuery<Lending>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<Lending> => unwrapApiResult(await getLending(requireOwnerId(owner))),
    queryKey: lendingKey(owner),
  });
  return { connection, endpoints, instance, instanceKey: key, lending };
};

const useInstanceDetailReads = (
  owner: BorrowerOwner | undefined,
  instanceId: string,
  isDeleting: boolean,
): InstanceDetailReads => {
  const { compute, consoleReads, publication } = useApiUseCases();
  return useInstanceDetailQueries({
    compute,
    getLending: consoleReads.getLending,
    instanceId,
    isDeleting,
    owner,
    publication,
  });
};

export type { InstanceDetailReads };
export { useInstanceDetailReads };
