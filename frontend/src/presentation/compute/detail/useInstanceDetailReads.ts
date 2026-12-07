import { type QueryKey, type UseQueryResult, useQuery } from "@tanstack/react-query";
import type {
  ComputeUseCases,
  InstanceConnection,
  InstanceEndpoint,
} from "../../../application/compute/instances.ts";
import type { BorrowerOwner } from "../../../application/identity/ownerSelection.ts";
import type {
  ConsoleLending,
  ConsoleReads,
  NoConsoleLending,
} from "../../../application/lending/consoleReads.ts";
import type { ComputeInstance } from "../../../domain/compute/instance.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { itemQueryKey, ownerQueryKey } from "../../query/queryKeys.ts";

const refreshIntervalMs = 3000;
const noOwnerInstanceKey: QueryKey = ["compute", "no-owner", "instance"];
const noOwnerEndpointsKey: QueryKey = ["publication", "no-owner", "endpoints"];
const noOwnerLendingKey: QueryKey = ["lending", "no-owner"];

type Lending = ConsoleLending | NoConsoleLending;
type RefreshSchedule = typeof refreshIntervalMs | false;

interface QuerySnapshot<Data> {
  readonly state: { readonly data: Data | undefined };
}

interface InstanceDetailReads {
  readonly instance: UseQueryResult<ComputeInstance, Error>;
  readonly connection: UseQueryResult<InstanceConnection, Error>;
  readonly endpoints: UseQueryResult<readonly InstanceEndpoint[], Error>;
  readonly lending: UseQueryResult<Lending, Error>;
  readonly instanceKey: QueryKey;
}

const ownerId = (owner: BorrowerOwner | undefined): string => {
  if (owner === undefined) {
    throw new Error("表示できる持ち主がありません。");
  }
  return owner.id;
};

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
  ): ((snapshot: QuerySnapshot<readonly InstanceEndpoint[]>) => RefreshSchedule) =>
  ({ state }: QuerySnapshot<readonly InstanceEndpoint[]>): RefreshSchedule => {
    const hasActiveEndpointOperation =
      state.data?.some(
        (endpoint: InstanceEndpoint) =>
          endpoint.instanceId === instanceId && endpoint.activeOperationId !== undefined,
      ) === true;
    if (hasActiveEndpointOperation) {
      return refreshIntervalMs;
    }
    return false;
  };

const useInstanceDetailQueries = (
  owner: BorrowerOwner | undefined,
  instanceId: string,
  compute: ComputeUseCases,
  getLending: ConsoleReads["getLending"],
): InstanceDetailReads => {
  const key = instanceKey(owner, instanceId);
  const instance = useQuery<ComputeInstance>({
    enabled: owner !== undefined && instanceId.length > 0,
    queryFn: async (): Promise<ComputeInstance> =>
      unwrapApiResult(await compute.getInstance(instanceId)),
    queryKey: key,
    refetchInterval: refreshInstance,
  });
  const connection = useQuery<InstanceConnection>({
    enabled: instance.data !== undefined,
    queryFn: async (): Promise<InstanceConnection> =>
      unwrapApiResult(await compute.getConnection(instanceId)),
    queryKey: ["compute", owner?.kind ?? "none", owner?.id ?? "", "connection", instanceId],
    refetchInterval: refreshConnection,
  });
  const endpoints = useQuery<readonly InstanceEndpoint[]>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<readonly InstanceEndpoint[]> =>
      unwrapApiResult(await compute.listEndpoints(ownerId(owner))),
    queryKey: endpointsKey(owner),
    refetchInterval: endpointsRefreshFor(instanceId),
  });
  const lending = useQuery<Lending>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<Lending> => unwrapApiResult(await getLending(ownerId(owner))),
    queryKey: lendingKey(owner),
  });
  return { connection, endpoints, instance, instanceKey: key, lending };
};

const useInstanceDetailReads = (
  owner: BorrowerOwner | undefined,
  instanceId: string,
): InstanceDetailReads => {
  const { compute, consoleReads } = useApiUseCases();
  return useInstanceDetailQueries(owner, instanceId, compute, consoleReads.getLending);
};

export type { InstanceDetailReads };
export { useInstanceDetailReads };
