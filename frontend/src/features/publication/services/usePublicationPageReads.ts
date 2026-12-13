import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import { instancesOptions } from "../../../api/compute.ts";
import { lendingOptions } from "../../../api/lending.ts";
import type { PublicationEndpoint } from "../../../api/publication.ts";
import { endpointsOptions, publicNamesOptions } from "../../../api/publication.ts";
import type { ComputeInstance } from "../../compute/public.ts";
import type { BorrowerOwner } from "../../identity/public.ts";
import type { Lending } from "../../lending/public.ts";
import type { PublicName } from "../publications.ts";

interface PublicationPageReads {
  readonly endpoints: UseQueryResult<readonly PublicationEndpoint[]>;
  readonly instances: UseQueryResult<readonly ComputeInstance[]>;
  readonly lending: UseQueryResult<Lending>;
  readonly names: UseQueryResult<readonly PublicName[]>;
}

const usePublicationPageReads = (owner: BorrowerOwner): PublicationPageReads => ({
  endpoints: useQuery(endpointsOptions(owner)),
  instances: useQuery(instancesOptions(owner)),
  lending: useQuery(lendingOptions(owner)),
  names: useQuery(publicNamesOptions(owner)),
});

export type { PublicationPageReads };
export { usePublicationPageReads };
