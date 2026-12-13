import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import { ApiQueryError } from "../../../api/apiErrors.ts";
import {
  type AdminUser,
  adminOrganizationsOptions,
  adminUsersOptions,
  type Organization,
} from "../../../api/identity.ts";
import type { LendingEndImpact } from "../../../api/lending.ts";
import {
  adminLendingEndpointsOptions,
  adminLendingInstancesOptions,
  adminLendingOptions,
  type BorrowerLending,
} from "../../../api/lending.ts";
import type { LendingRead } from "../useNamedLendings.ts";

const missingBorrowerName = new ApiQueryError({ kind: "unexpected", status: undefined });

const useBorrowerName = (
  lending: BorrowerLending | undefined,
): UseQueryResult<string | undefined> => {
  const users = useQuery({
    ...adminUsersOptions(),
    enabled: lending?.borrowerKind === "user",
    select: (rows: readonly AdminUser[]): string | undefined =>
      rows.find(({ id }) => id === lending?.borrowerId)?.displayName,
  });
  const organizations = useQuery({
    ...adminOrganizationsOptions(),
    enabled: lending?.borrowerKind === "organization",
    select: (rows: readonly Organization[]): string | undefined =>
      rows.find(({ id }) => id === lending?.borrowerId)?.name,
  });
  if (lending?.borrowerKind === "user") {
    return users;
  }
  return organizations;
};

const useLendingImpact = (id: string): LendingRead<LendingEndImpact> => {
  const lending = useQuery(adminLendingOptions(id));
  const borrower = lending.data;
  const owner = useBorrowerName(borrower);
  const instances = useQuery({
    ...adminLendingInstancesOptions(id),
    enabled: borrower !== undefined,
  });
  const endpoints = useQuery({
    ...adminLendingEndpointsOptions(id),
    enabled: borrower !== undefined,
  });
  const error = lending.error ?? owner.error ?? instances.error ?? endpoints.error;
  const refetch = (): void => {
    lending.refetch().catch(() => undefined);
    if (borrower !== undefined) {
      owner.refetch().catch(() => undefined);
      instances.refetch().catch(() => undefined);
      endpoints.refetch().catch(() => undefined);
    }
  };
  if (
    error !== null ||
    borrower === undefined ||
    owner.isPending ||
    instances.data === undefined ||
    endpoints.data === undefined
  ) {
    return { data: undefined, error: error ?? undefined, refetch };
  }
  return impactResult({
    borrower,
    endpoints: endpoints.data,
    instances: instances.data,
    name: owner.data,
    refetch,
  });
};

interface ImpactValues {
  readonly borrower: BorrowerLending;
  readonly name: string | undefined;
  readonly instances: readonly { readonly name: string }[];
  readonly endpoints: readonly { readonly publicName: string }[];
  readonly refetch: () => void;
}

const impactResult = ({
  borrower,
  name,
  instances,
  endpoints,
  refetch,
}: ImpactValues): LendingRead<LendingEndImpact> => {
  if (name === undefined || name.trim().length === 0) {
    return { data: undefined, error: missingBorrowerName, refetch };
  }
  return {
    data: {
      id: borrower.id,
      instances: instances.map((instance) => instance.name),
      name,
      publications: endpoints.map((endpoint) => endpoint.publicName),
      status: borrower.status,
    },
    error: undefined,
    refetch,
  };
};

export { useLendingImpact };
