import { type QueryKey, type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ComputeInstance } from "../../application/compute/instances.ts";
import type { BorrowerOwner } from "../../application/identity/ownerSelection.ts";
import type { Lending } from "../../application/lending/consoleReads.ts";
import type { PublicationEndpoint } from "../../application/publication/endpoints.ts";
import type { PublicName } from "../../application/publication/publications.ts";
import { unwrapApiResult } from "../api/apiErrors.ts";
import { useApiUseCases } from "../app/apiUseCasesContext.ts";
import { ownerQueryKey } from "../query/queryKeys.ts";

interface PublicationPageReads {
  readonly endpoints: UseQueryResult<readonly PublicationEndpoint[]>;
  readonly instances: UseQueryResult<readonly ComputeInstance[]>;
  readonly lending: UseQueryResult<Lending>;
  readonly names: UseQueryResult<readonly PublicName[]>;
}

const endpointsKey = (owner: BorrowerOwner): QueryKey =>
  ownerQueryKey("publication", owner, "endpoints");
const instancesKey = (owner: BorrowerOwner): QueryKey =>
  ownerQueryKey("compute", owner, "instances");
const namesKey = (owner: BorrowerOwner): QueryKey => ownerQueryKey("publication", owner, "names");

const usePublicationPageReads = (owner: BorrowerOwner): PublicationPageReads => {
  const { compute, consoleReads, publication, publicationActions } = useApiUseCases();
  return {
    endpoints: useQuery({
      queryFn: async (): Promise<readonly PublicationEndpoint[]> =>
        unwrapApiResult(await publication.listEndpoints(owner.id)),
      queryKey: endpointsKey(owner),
    }),
    instances: useQuery({
      queryFn: async (): Promise<readonly ComputeInstance[]> =>
        unwrapApiResult(await compute.listInstances(owner.id)),
      queryKey: instancesKey(owner),
    }),
    lending: useQuery({
      queryFn: async (): Promise<Lending> =>
        unwrapApiResult(await consoleReads.getLending(owner.id)),
      queryKey: ownerQueryKey("lending", owner, "home"),
    }),
    names: useQuery({
      queryFn: async (): Promise<readonly PublicName[]> =>
        unwrapApiResult(await publicationActions.names(owner.id)),
      queryKey: namesKey(owner),
    }),
  };
};

export type { PublicationPageReads };
export { endpointsKey, instancesKey, namesKey, usePublicationPageReads };
